import { readFileSync } from "node:fs";
import { join } from "node:path";

import type { FastifyInstance } from "fastify";
import type { Member, User } from "oceanic.js";

import { ASSET_DIR, Millis } from "~/constants";
import { db, ExpressionType, ExpressionUsageType } from "~/db";
import {
    filterServerExpressions,
    getXpLeaders,
    getXpTotals,
    topExpressions,
    topExpressionUsers
} from "~/db/leaderboards";
import { getLevelForXp, getXpForLevel, getXpForUser } from "~/modules/xp";
import { getBotStats } from "~/util/botStats";
import { Deduper } from "~/util/Deduper";
import { getHomeGuild } from "~/util/discord";
import { ttlLazy } from "~/util/lazy";
import { resolveUser } from "~/util/resolvers";
import { Vaius } from "~/Vaius";

const pageSize = 20;
const pageSchema = { type: "integer", minimum: 1, maximum: 1000000, default: 1 };
const memberIdSchema = { type: "string", pattern: "^[0-9]{17,20}$" };

// English short names from Unicode's emoji-test.txt (Emoji 18.0), keyed without variation selectors.
const emojiNames: Record<string, string> = JSON.parse(
    readFileSync(join(ASSET_DIR, "unicode/emoji-names.json"), "utf8")
);

function unicodeName(id: string, name: string) {
    if (id !== name) {
        return null;
    }

    return emojiNames[id.replaceAll("\uFE0F", "")] ?? null;
}

const expressionBoards = {
    emojis: [ExpressionType.EMOJI, ExpressionUsageType.MESSAGE],
    reactions: [ExpressionType.EMOJI, ExpressionUsageType.REACTION],
    stickers: [ExpressionType.STICKER, ExpressionUsageType.MESSAGE]
} as const;

export type ExpressionBoard = keyof typeof expressionBoards;

const cachedXpTotals = ttlLazy(getXpTotals, Millis.MINUTE);

function cacheTopExpressions(board: ExpressionBoard) {
    const [type, usage] = expressionBoards[board];
    return ttlLazy(() => topExpressions(type, usage).execute(), Millis.MINUTE);
}

const serverExpressions = {
    emojis: cacheTopExpressions("emojis"),
    reactions: cacheTopExpressions("reactions"),
    stickers: cacheTopExpressions("stickers")
};

const missingMembers = new Deduper<string>(5 * Millis.MINUTE);

async function withUserProfiles<T extends { userId: string }>(rows: T[], fallbackUserId?: string) {
    const guild = getHomeGuild();
    const accounts = new Map<string, Member | User>();
    const missing: string[] = [];

    for (const { userId } of rows) {
        const account = guild?.members.get(userId) ?? Vaius.users.get(userId);
        if (account) {
            accounts.set(userId, account);
        } else if (!missingMembers.has(userId)) {
            missing.push(userId);
        }
    }

    if (guild && !guild.unavailable && missing.length) {
        const members = await guild.requestMembers({ userIDs: missing, timeout: 3000 }).catch(() => []);
        for (const member of members) {
            accounts.set(member.id, member);
        }
        for (const id of missing) {
            if (!accounts.has(id)) {
                missingMembers.add(id);
            }
        }
    }

    if (fallbackUserId && !accounts.has(fallbackUserId)) {
        const user = await resolveUser(fallbackUserId);
        if (user) {
            accounts.set(fallbackUserId, user);
        }
    }

    return rows.map(row => {
        const account = accounts.get(row.userId);
        const user = account && "user" in account ? account.user : account;
        return {
            ...row,
            name: user?.username ?? row.userId,
            avatarUrl: account?.avatarURL("webp", 128) ?? null
        };
    });
}

function isDeleted(board: ExpressionBoard, id: string, name: string) {
    if (id === name && board !== "stickers") {
        return false;
    }

    const guild = getHomeGuild();
    if (!guild || guild.unavailable) {
        return null;
    }
    const expressions = board === "stickers" ? guild.stickers : guild.emojis;
    return !expressions.has(id);
}

function pagination(requestedPage: number, totalItems: number) {
    const totalPages = Math.ceil(totalItems / pageSize);
    const page = Math.max(1, Math.min(requestedPage, totalPages));
    return {
        page,
        totalPages,
        totalItems,
        offset: (page - 1) * pageSize,
        hasNext: page < totalPages
    };
}

async function xpLeaderboard(page: number) {
    const totals = await cachedXpTotals();
    const result = pagination(page, totals.userCount);
    const leaders = await getXpLeaders(result.offset, pageSize);
    const users = await withUserProfiles(leaders);
    return {
        ...result,
        ...totals,
        rows: users.map(user => ({ ...user, level: getLevelForXp(user.xp) }))
    };
}

async function memberProfile(id: string) {
    const { xp } = await getXpForUser({ id });
    const tracked =
        xp > 0 || (await db.selectFrom("expressionUses").select("userId").where("userId", "=", id).executeTakeFirst());
    const level = getLevelForXp(xp);
    const [user] = tracked ? await withUserProfiles([{ userId: id }], id) : [];
    return {
        id,
        name: user?.name ?? id,
        avatarUrl: user?.avatarUrl ?? null,
        xp,
        level,
        levelStartXp: Math.max(0, getXpForLevel(level)),
        nextLevelXp: getXpForLevel(level + 1)
    };
}

interface ExpressionQuery {
    page: number;
    user?: string;
    q?: string;
    serverOnly?: boolean;
}

async function expressionLeaderboard(board: ExpressionBoard, { page, user, q = "", serverOnly }: ExpressionQuery) {
    const [type, usage] = expressionBoards[board];
    let ranked = user ? await topExpressions(type, usage, user).execute() : await serverExpressions[board]();
    if (serverOnly && type === ExpressionType.EMOJI) {
        const guild = getHomeGuild();
        ranked = guild && !guild.unavailable ? filterServerExpressions(ranked, guild.emojis) : [];
    }

    const term = q.trim().toLowerCase();
    const matches = term
        ? ranked.filter(
              row =>
                  row.name.toLowerCase().includes(term) ||
                  row.id.includes(term) ||
                  unicodeName(row.id, row.name)?.toLowerCase().includes(term)
          )
        : ranked;
    const result = pagination(page, matches.length);
    const rows = matches.slice(result.offset, result.offset + pageSize);
    return {
        ...result,
        rows: rows.map(row => ({
            ...row,
            unicodeName: unicodeName(row.id, row.name),
            deleted: isDeleted(board, row.id, row.name)
        }))
    };
}

async function expressionUsers(board: ExpressionBoard, id: string, page: number) {
    const [type, usage] = expressionBoards[board];
    const expression = await db
        .selectFrom("expressions")
        .innerJoin("expressionUses", "expressions.id", "expressionUses.id")
        .select(["name", "formatType"])
        .select(({ fn }) => fn.count<number>("userId").distinct().as("userCount"))
        .where("expressions.id", "=", id)
        .where("expressionType", "=", type)
        .where("usageType", "=", usage)
        .groupBy("expressions.id")
        .executeTakeFirst();
    const result = pagination(page, expression?.userCount ?? 0);
    const rows = await topExpressionUsers(type, usage, id).offset(result.offset).limit(pageSize).execute();
    return {
        ...result,
        rows: await withUserProfiles(rows),
        name: expression?.name ?? id,
        unicodeName: expression ? unicodeName(id, expression.name) : null,
        formatType: expression?.formatType ?? null,
        deleted: expression ? isDeleted(board, id, expression.name) : null
    };
}

export type XpLeaderboard = Awaited<ReturnType<typeof xpLeaderboard>>;
export type MemberProfile = Awaited<ReturnType<typeof memberProfile>>;
export type ExpressionLeaderboard = Awaited<ReturnType<typeof expressionLeaderboard>>;
export type ExpressionUsers = Awaited<ReturnType<typeof expressionUsers>>;

export async function registerStats(server: FastifyInstance) {
    const pagination = { querystring: { type: "object", properties: { page: pageSchema } } };
    const boardParams = { type: "object", properties: { board: { enum: Object.keys(expressionBoards) } } };

    server.get("/bot", async () => getBotStats());
    server.get<{ Querystring: { page: number } }>("/xp", { schema: pagination }, req => xpLeaderboard(req.query.page));
    server.get<{ Params: { id: string } }>(
        "/members/:id",
        {
            schema: { params: { type: "object", properties: { id: memberIdSchema } } }
        },
        req => memberProfile(req.params.id)
    );

    server.get<{ Params: { board: ExpressionBoard }; Querystring: ExpressionQuery }>(
        "/expressions/:board",
        {
            schema: {
                params: boardParams,
                querystring: {
                    type: "object",
                    properties: {
                        page: pageSchema,
                        user: memberIdSchema,
                        q: { type: "string", maxLength: 128 },
                        serverOnly: { type: "boolean" }
                    }
                }
            }
        },
        req => expressionLeaderboard(req.params.board, req.query)
    );

    server.get<{ Params: { board: ExpressionBoard }; Querystring: { page: number; id: string } }>(
        "/expressions/:board/users",
        {
            schema: {
                params: boardParams,
                querystring: {
                    type: "object",
                    properties: { page: pageSchema, id: { type: "string", minLength: 1, maxLength: 128 } },
                    required: ["id"]
                }
            }
        },
        req => expressionUsers(req.params.board, req.query.id, req.query.page)
    );
}
