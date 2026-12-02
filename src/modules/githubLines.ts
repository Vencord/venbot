import { Message, MessageFlags } from "oceanic.js";

import { Bytes, Millis, ZWSP } from "~/constants";
import { reply } from "~/util/discord";
import { readLimitedStream } from "~/util/fetch";
import { ignoreErrors, silently } from "~/util/functions";
import { isTruthy } from "~/util/guards";
import { getPublicUrl } from "~/util/publicHttp";
import { stripIndentString, toCodeblock } from "~/util/text";

const LINE_LINK = /(?<!<)https?:\/\/[^\s<>|#]+#L(\d+)(?:-L?(\d+))?/gi;
const GITHUB_FILE = /^(\/[^/]+\/[^/]+)\/blob\/([^/]+)\/(.+)$/;
const GITLAB_FILE = /^(\/(?:[^/]+\/)+?[^/]+\/-)\/blob\/([^/]+)\/(.+)$/;
const GITEA_FILE = /^(\/(?:[^/]+\/)+?[^/]+)\/src\/((?:branch|tag|commit)\/[^/]+)\/(.+)$/;

const MAX_LINKS_PER_MESSAGE = 3;

function getRawFile(url: URL) {
    const github = url.hostname === "github.com";
    const match = github
        ? GITHUB_FILE.exec(url.pathname)
        : (GITLAB_FILE.exec(url.pathname) ?? GITEA_FILE.exec(url.pathname));
    if (!match) {
        return;
    }

    const [, repo, ref, encodedPath] = match;
    const path = ignoreErrors(() => decodeURIComponent(encodedPath));
    if (!path) {
        return;
    }

    const raw = new URL(github ? "https://raw.githubusercontent.com" : url.origin);
    if (github) {
        raw.pathname = `${repo}/${ref.replace(/%2f/gi, "/")}/${encodedPath}`;
    } else {
        raw.pathname = `${repo}/raw/${ref}/${encodedPath}`;
        const refType = url.searchParams.get("ref_type");
        if (repo.endsWith("/-") && (refType === "heads" || refType === "tags")) {
            raw.searchParams.set("ref_type", refType);
        }
    }

    return { raw, path };
}

interface LineLink {
    raw: URL;
    path: string;
    start: number;
    end: number;
    url: string;
    spoiler: boolean;
}

function findLineLinks(input: string) {
    const spoilers = Array.from(input.matchAll(/(?<!\\)\|\|[\s\S]+?(?<!\\)\|\|/g));
    const links = new Map<string, LineLink>();

    for (const match of input.matchAll(LINE_LINK)) {
        const start = Number(match[1]);
        const end = Number(match[2] ?? match[1]);
        const url = URL.parse(match[0]);
        if (!url || url.username || url.password || !Number.isSafeInteger(end) || start < 1 || start > end) {
            continue;
        }

        const file = getRawFile(url);
        if (!file) {
            continue;
        }

        url.hash = `L${start}-L${end}`;
        const key = file.raw.href + url.hash;
        if (links.has(key)) {
            continue;
        }

        const spoiler = spoilers.some(span => span.index < match.index && match.index < span.index + span[0].length);
        links.set(key, { ...file, start, end, url: url.href, spoiler });
        if (links.size === MAX_LINKS_PER_MESSAGE) {
            break;
        }
    }

    return links.values();
}

async function resolveLineLink({ raw, path, start, end, url, spoiler }: LineLink) {
    const response = await getPublicUrl(raw, AbortSignal.timeout(10 * Millis.SECOND));
    const type = response.headers["content-type"] ?? "";
    if (
        response.statusCode !== 200 ||
        /^text\/html\b/i.test(type) ||
        Number(response.headers["content-length"]) > Bytes.MB
    ) {
        response.destroy();
        return;
    }

    const text = await readLimitedStream(response, Bytes.MB);
    if (text == null || text.includes("\0")) {
        return;
    }

    const content = text
        .split(/\r?\n/)
        .slice(start - 1, end)
        .join("\n");
    return { name: path.split("/").pop()!, path, content, url, spoiler };
}

export async function resolveGithubLines(input: string) {
    const files = await Promise.all(Array.from(findLineLinks(input), link => silently(resolveLineLink(link))));
    return files.filter(isTruthy);
}

export async function handleGithubLines(msg: Message) {
    if (!/#L\d/i.test(msg.content)) {
        return;
    }

    const files = await resolveGithubLines(msg.content);
    if (!files.length) {
        return;
    }

    const content = files
        .map(file => {
            const ext = file.name.split(".").pop();
            const language = ext && /^\w+$/.test(ext) ? ext : undefined;
            const snippet = `**${file.path}**\n${toCodeblock(stripIndentString(file.content), language)}`;
            if (file.spoiler) {
                return `||${snippet.replace(/\|(?=\|)/g, "|" + ZWSP)}||`;
            }

            return snippet;
        })
        .join("\n\n");

    if (content.length > 2000) {
        return;
    }

    silently(reply(msg, { content }).then(() => msg.edit({ flags: msg.flags | MessageFlags.SUPPRESS_EMBEDS })));
}
