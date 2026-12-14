import type {
    ExpressionBoard,
    ExpressionLeaderboard,
    ExpressionUsers,
    MemberProfile,
    XpLeaderboard
} from "venbot/src/http/stats";
import type { getBotStats } from "venbot/src/util/botStats";

async function get<T>(path: string): Promise<T> {
    const response = await fetch(`/api/${path}`);
    if (!response.ok) {
        throw new Error("Could not load these statistics.");
    }

    return response.json();
}

export const getBot = () => get<ReturnType<typeof getBotStats>>("bot");
export const getXp = (page: number) => get<XpLeaderboard>(`xp?page=${page}`);
export const getMember = (id: string) => get<MemberProfile>(`members/${encodeURIComponent(id)}`);

export function getExpressions(
    board: ExpressionBoard,
    page: number,
    user: string | null,
    query: string,
    serverOnly: boolean
) {
    const params = new URLSearchParams({ page: String(page) });
    if (query) {
        params.set("q", query);
    }
    if (user) {
        params.set("user", user);
    }
    if (serverOnly) {
        params.set("serverOnly", "true");
    }
    return get<ExpressionLeaderboard>(`expressions/${board}?${params}`);
}

export function getExpressionUsers(board: ExpressionBoard, page: number, id: string) {
    const params = new URLSearchParams({ page: String(page), id });
    return get<ExpressionUsers>(`expressions/${board}/users?${params}`);
}
