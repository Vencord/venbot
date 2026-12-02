export const boards = {
    xp: "XP",
    emojis: "Emojis",
    reactions: "Reactions",
    stickers: "Stickers"
} as const;

export const params = new URLSearchParams(location.search);
export const page = Number(params.get("page") ?? 1);
export const user = params.get("user");

export function memberLink(id: string) {
    return `/xp?${new URLSearchParams({ user: id })}`;
}

export function pageLink(number: number, href: string) {
    const url = new URL(href);
    url.searchParams.set("page", String(number));
    return url.pathname + url.search;
}
