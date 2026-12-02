import type { FastifyInstance } from "fastify";
import type { Member, User } from "oceanic.js";

import { Millis } from "~/constants";
import { db, ExpressionType, ExpressionUsageType } from "~/db";
import { getXpLeaders, getXpTotals, topExpressions, topExpressionUsers } from "~/db/leaderboards";
import { getLevelForXp, getXpForLevel, getXpForUser } from "~/modules/xp";
import { getBotStats } from "~/util/botStats";
import { Deduper } from "~/util/Deduper";
import { getHomeGuild } from "~/util/discord";
import { ttlLazy } from "~/util/lazy";
import { Vaius } from "~/Vaius";

const pageSize = 20;
const pageSchema = { type: "integer", minimum: 1, maximum: 1000000, default: 1 };
const memberIdSchema = { type: "string", pattern: "^[0-9]{17,20}$" };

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

async function withUserProfiles<T extends { userId: string }>(rows: T[]) {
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

function pageOf<T>(rows: T[], page: number) {
    return {
        rows: rows.slice(0, pageSize),
        offset: (page - 1) * pageSize,
        hasNext: rows.length > pageSize
    };
}

async function xpLeaderboard(page: number) {
    const leaders = await getXpLeaders((page - 1) * pageSize, pageSize + 1);
    const totals = await cachedXpTotals();
    const result = pageOf(leaders, page);
    const users = await withUserProfiles(result.rows);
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
    const [user] = tracked ? await withUserProfiles([{ userId: id }]) : [];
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

async function expressionLeaderboard(board: ExpressionBoard, page: number, userId?: string, search = "") {
    const [type, usage] = expressionBoards[board];
    const ranked = userId ? await topExpressions(type, usage, userId).execute() : await serverExpressions[board]();
    const term = search.trim().toLowerCase();
    const matches = term
        ? ranked.filter(row => row.name.toLowerCase().includes(term) || row.id.includes(term))
        : ranked;
    const offset = (page - 1) * pageSize;
    const result = pageOf(matches.slice(offset, offset + pageSize + 1), page);
    return {
        ...result,
        rows: result.rows.map(row => ({ ...row, deleted: isDeleted(board, row.id, row.name) }))
    };
}

async function expressionUsers(board: ExpressionBoard, id: string, page: number) {
    const [type, usage] = expressionBoards[board];
    const expression = await db
        .selectFrom("expressions")
        .innerJoin("expressionUses", "expressions.id", "expressionUses.id")
        .select(["expressions.id", "name", "formatType"])
        .where("expressions.id", "=", id)
        .where("expressionType", "=", type)
        .where("usageType", "=", usage)
        .executeTakeFirst();
    const rows = await topExpressionUsers(type, usage, id)
        .offset((page - 1) * pageSize)
        .limit(pageSize + 1)
        .execute();
    const result = pageOf(rows, page);
    return {
        ...result,
        rows: await withUserProfiles(result.rows),
        name: expression?.name ?? id,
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

    server.get<{ Params: { board: ExpressionBoard }; Querystring: { page: number; user?: string; q?: string } }>(
        "/expressions/:board",
        {
            schema: {
                params: boardParams,
                querystring: {
                    type: "object",
                    properties: { page: pageSchema, user: memberIdSchema, q: { type: "string", maxLength: 128 } }
                }
            }
        },
        req => expressionLeaderboard(req.params.board, req.query.page, req.query.user, req.query.q)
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
