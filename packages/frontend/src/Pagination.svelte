<script lang="ts">
    import { pageLink } from "./navigation";

    interface Props {
        page: number;
        totalPages: number;
        totalItems: number;
        href?: string;
    }

    let { page, totalPages, totalItems, href = location.href }: Props = $props();

    const links = $derived([
        { label: "First page", target: 1, enabled: page > 1, path: "M5 5v14m13-14-7 7 7 7" },
        { label: "Previous page", target: page - 1, enabled: page > 1, path: "m15 5-7 7 7 7", rel: "prev" },
        { label: "Next page", target: page + 1, enabled: page < totalPages, path: "m9 5 7 7-7 7", rel: "next" },
        { label: "Last page", target: totalPages, enabled: page < totalPages, path: "M19 5v14M6 5l7 7-7 7" }
    ]);

    function goToPage(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
        event.preventDefault();
        const target = Number(new FormData(event.currentTarget).get("page"));
        location.assign(pageLink(target, href));
    }
</script>

<nav class="pagination" aria-label="Leaderboard pages">
    <span>
        {totalPages ? `Page ${page.toLocaleString()} of ${totalPages.toLocaleString()}` : "0 pages"}
        · {totalItems.toLocaleString()}
        {totalItems === 1 ? "item" : "items"}
    </span>

    {#if totalPages > 1}
        <div class="page-links">
            {#each links as link (link.label)}
                <a
                    class="page-link"
                    aria-label={link.label}
                    title={link.label}
                    aria-disabled={!link.enabled}
                    href={link.enabled ? pageLink(link.target, href) : undefined}
                    rel={link.rel}
                >
                    <svg
                        aria-hidden="true"
                        width="18"
                        height="18"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                    >
                        <path d={link.path} />
                    </svg>
                </a>
            {/each}
        </div>

        <form onsubmit={goToPage}>
            <label for="goto-page">Go to page</label>
            <input id="goto-page" type="number" name="page" min="1" max={totalPages} required />
            <button type="submit">Go</button>
        </form>
    {/if}
</nav>

<style>
    .pagination,
    form,
    .page-links {
        display: flex;
        align-items: center;
    }
    .pagination {
        flex-wrap: wrap;
        justify-content: space-between;
        gap: 0.75rem;
        margin-top: 1rem;
        font-size: 0.9rem;
    }
    form {
        gap: 0.5rem;
    }
    input {
        width: 5rem;
    }
    .page-links {
        gap: 0.25rem;
    }
    .page-link {
        display: grid;
        place-items: center;
        padding: 0.5rem;
        background: var(--surface);
        border: 1px solid var(--muted);
        border-radius: 0.35rem;
    }
    .page-link[href]:hover {
        border-color: var(--blue);
    }
    .page-link[aria-disabled="true"] {
        color: var(--muted);
        opacity: 0.5;
    }
</style>
