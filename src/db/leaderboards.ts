import { db, ExpressionType, ExpressionUsageType } from "./index";

export function getXpTotals() {
    return db
        .selectFrom("xp")
        .select(({ fn, val }) => [
            fn.countAll<number>().as("userCount"),
            fn.coalesce(fn.sum<number>("xp"), val(0)).as("totalXp")
        ])
        .executeTakeFirstOrThrow();
}

export function getXpLeaders(offset: number, limit: number) {
    return db
        .selectFrom("xp")
        .select(["userId", "xp"])
        .orderBy("xp", "desc")
        .orderBy("userId")
        .offset(offset)
        .limit(limit)
        .execute();
}

export function topExpressions(expressionType: ExpressionType, usageType: ExpressionUsageType, userId?: string) {
    let query = db
        .selectFrom("expressionUses")
        .innerJoin("expressions", "expressions.id", "expressionUses.id")
        .select(({ fn }) => [
            "expressions.id",
            "expressions.name",
            "expressions.formatType",
            fn.countAll<number>().as("count"),
            fn.sum<number>(fn.countAll()).over().as("totalCount")
        ])
        .where(eb => eb.and({ expressionType, usageType }))
        .groupBy("expressions.id")
        .orderBy("count", "desc")
        .orderBy("expressions.id");

    if (userId) {
        query = query.where("userId", "=", userId);
    }

    return query;
}

export function filterServerExpressions<T extends { id: string; count: number }>(
    rows: T[],
    available: { has(id: string): boolean }
) {
    const filtered = rows.filter(row => available.has(row.id));
    const totalCount = filtered.reduce((total, row) => total + row.count, 0);
    return filtered.map(row => ({ ...row, totalCount }));
}

export function topExpressionUsers(expressionType: ExpressionType, usageType: ExpressionUsageType, id: string) {
    return db
        .selectFrom("expressionUses")
        .select(({ fn }) => [
            "userId",
            fn.countAll<number>().as("count"),
            fn.sum<number>(fn.countAll()).over().as("totalCount")
        ])
        .where(eb => eb.and({ expressionType, usageType, id }))
        .groupBy("userId")
        .orderBy("count", "desc")
        .orderBy("userId");
}
