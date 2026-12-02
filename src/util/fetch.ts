import { createWriteStream } from "fs";
import { Readable } from "stream";
import { finished } from "stream/promises";

import Config from "~/config";
import { Millis } from "~/constants";

import { ttlLazy } from "./lazy";
import { sleep } from "./time";

type Url = string | URL;

export class FetchError extends Error {
    name = this.constructor.name;

    constructor(
        message: string,
        public readonly cause: string | null,
        public readonly code: number,
        public readonly response: Response
    ) {
        super(message);
    }
}

/**
 * @param options.retryCount Number of times to retry on network failure. Default is 3.
 * @param options.retryDelayMs Delay between retries in milliseconds. Default is 1000.
 */
export async function doFetch(
    url: Url,
    init?: RequestInit,
    options: { retryCount?: number; retryDelayMs?: number } = {}
): Promise<Response> {
    const { retryCount = 3, retryDelayMs = 1000 } = options;

    for (let attempt = 0; ; attempt++) {
        try {
            var res = await fetch(url, init);
            break;
        } catch (err) {
            if (attempt >= retryCount) throw err;

            await sleep(retryDelayMs);
        }
    }

    if (res.ok) return res;

    let message = `${init?.method ?? "GET"} ${url}: ${res.status} ${res.statusText}`;
    let cause: string | null = null;
    try {
        cause = await res.text();
        message += `\n${cause.slice(0, 500)}`;
    } catch {}

    throw new FetchError(message, cause, res.status, res);
}

export async function readLimitedText(res: Response, maxBytes: number): Promise<string | null> {
    const contentLength = Number(res.headers.get("content-length"));
    if (contentLength > maxBytes) {
        await res.body?.cancel();
        return null;
    }
    if (!res.body) {
        return "";
    }

    const reader = res.body.getReader();
    const chunks: Uint8Array[] = [];
    let total = 0;

    try {
        while (true) {
            const { done, value } = await reader.read();
            if (done) {
                break;
            }

            total += value.byteLength;
            if (total > maxBytes) {
                await reader.cancel();
                return null;
            }

            chunks.push(value);
        }
    } finally {
        reader.releaseLock();
    }

    return Buffer.concat(chunks).toString("utf8");
}

export async function fetchBuffer(url: Url, init?: RequestInit) {
    const res = await doFetch(url, init);
    return Buffer.from(await res.arrayBuffer());
}

export async function fetchJson<T = any>(url: Url, options?: RequestInit) {
    const res = await doFetch(url, options);
    return res.json() as Promise<T>;
}

export async function downloadToFile(url: Url, path: string, init?: RequestInit) {
    const res = await doFetch(url, init);
    if (!res.body) throw new Error(`Download ${url}: response body is empty`);

    const body = Readable.fromWeb(res.body);
    await finished(body.pipe(createWriteStream(path)));
}

export function makeCachedJsonFetch<T>(url: string, ttl = 5 * Millis.MINUTE) {
    return ttlLazy(() => doFetch(url).then(res => res.json() as Promise<T>), ttl);
}

export function getProxyUrl(target: Url) {
    const url = new URL(Config.googleProxy.url);
    url.searchParams.set("url", target.toString());
    return url;
}

export const fetchGoogle: typeof doFetch = async (url, init?) => {
    const { secret, url: proxyUrl } = Config.googleProxy;
    if (!secret || !proxyUrl) {
        return doFetch(url, init);
    }

    return doFetch(getProxyUrl(url), {
        ...init,
        headers: {
            ...init?.headers,
            Secret: secret
        }
    }).catch(err =>
        err instanceof FetchError && err.code === 429
            ? doFetch(url, init) // fall back to direct fetch if Proxy is rate limited (either by Cloudflare limit reached or Google)
            : Promise.reject(err)
    );
};
