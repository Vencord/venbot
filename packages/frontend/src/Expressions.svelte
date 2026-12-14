<script lang="ts">
    import type { ExpressionBoard } from "venbot/src/http/stats";

    import { getExpressions, getExpressionUsers } from "./api";
    import MemberName from "./MemberName.svelte";
    import { boards, memberLink, page, params, user } from "./navigation";
    import Pagination from "./Pagination.svelte";
    import Switch from "./Switch.svelte";

    let { board }: { board: ExpressionBoard } = $props();
    const id = params.get("id");

    let input = $state(params.get("q") ?? "");
    let resultsHref = $state(location.href);
    const resultsParams = $derived(new URL(resultsHref).searchParams);
    const query = $derived(resultsParams.get("q") ?? "");
    const serverOnly = $derived(board !== "stickers" && resultsParams.get("serverOnly") === "true");
    const resultsPage = $derived(Number(resultsParams.get("page") ?? 1));

    function updateFilter(key: string, value: string) {
        const url = new URL(location.href);
        url.searchParams.delete("page");
        if (value) {
            url.searchParams.set(key, value);
        } else {
            url.searchParams.delete(key);
        }

        history.replaceState(history.state, "", url);
        resultsHref = url.href;
    }

    $effect(() => {
        const term = input.trim();
        if (term === query.trim()) {
            return;
        }

        const timer = setTimeout(() => updateFilter("q", term), 200);
        return () => clearTimeout(timer);
    });

    let previewFailed = $state(false);

    function imageUrl(id: string, name: string, format: string, size = 64) {
        if ((board !== "stickers" && id === name) || format === "lottie") {
            return null;
        }
        return board === "stickers"
            ? `https://media.discordapp.net/stickers/${id}.${format === "apng" ? "png" : format}?size=${size}`
            : `https://cdn.discordapp.com/emojis/${id}.${format}?size=${size}`;
    }
</script>

{#snippet status(deleted: boolean | null)}
    {#if deleted}
        <small class="expression-status">Deleted</small>
    {:else if deleted === null}
        <small class="expression-status">Status unknown</small>
    {/if}
{/snippet}

{#if id}
    {#await getExpressionUsers(board, page, id)}
        <p role="status">Loading members…</p>
    {:then data}
        <h2>{data.name} {data.unicodeName ?? ""} {@render status(data.deleted)}</h2>

        {#if board === "stickers" && data.formatType}
            {@const image = imageUrl(id, data.name, data.formatType, 512)}
            {#if image && !previewFailed}
                <a class="sticker-preview" href={image} aria-label={`Open ${data.name} at full size`}>
                    <img
                        src={image}
                        alt={data.name}
                        width="320"
                        height="320"
                        onerror={() => {
                            previewFailed = true;
                        }}
                    />
                </a>
            {:else if data.formatType === "lottie"}
                <a href={`https://cdn.discordapp.com/stickers/${id}.json`}>Open Lottie animation file</a>
            {:else}
                <p class="summary">Sticker image unavailable.</p>
            {/if}
        {/if}

        <p class="summary">
            {board === "reactions" ? "Top reactors" : "Top users"} ·
            <a href={"/" + board}>All {board}</a>
        </p>

        {#if data.rows.length}
            <table>
                <thead>
                    <tr>
                        <th scope="col">Rank</th>
                        <th scope="col">Member</th>
                        <th scope="col" class="number">Uses</th>
                    </tr>
                </thead>

                <tbody>
                    {#each data.rows as row, i (row.userId)}
                        <tr>
                            <td class="rank">{data.offset + i + 1}</td>
                            <td class="name">
                                <a href={memberLink(row.userId)}>
                                    <MemberName name={row.name} avatarUrl={row.avatarUrl} />
                                </a>
                            </td>
                            <td class="number">{row.count.toLocaleString()}</td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        {:else}
            <p>No uses on this page.</p>
        {/if}
        <Pagination page={data.page} totalPages={data.totalPages} totalItems={data.totalItems} />
    {:catch}
        <p role="alert">
            Couldn't load these members. <a href={location.href}>Try again</a>
        </p>
    {/await}
{:else}
    <h2>Most-used {board}</h2>
    <div class="filters">
        <label class="search">
            <svg
                aria-hidden="true"
                width="18"
                height="18"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
            >
                <circle cx="10.5" cy="10.5" r="7" />
                <path d="m16 16 5 5" />
            </svg>
            <input
                type="search"
                aria-label={`Search ${board}`}
                placeholder={`Search ${board}…`}
                maxlength="128"
                bind:value={input}
            />
        </label>
        {#if board !== "stickers"}
            <Switch
                label="Server emoji only"
                checked={serverOnly}
                onchange={checked => updateFilter("serverOnly", checked ? "true" : "")}
            />
        {/if}
    </div>
    {#await getExpressions(board, resultsPage, user, query, serverOnly)}
        <p role="status">Loading {board}…</p>
    {:then data}
        {#if data.rows.length}
            {#if !query}
                <p class="summary">{data.rows[0].totalCount.toLocaleString()} total uses</p>
            {/if}

            <table>
                <thead>
                    <tr>
                        <th scope="col">Rank</th>
                        <th scope="col">{boards[board]}</th>
                        <th scope="col" class="number">Uses</th>
                    </tr>
                </thead>

                <tbody>
                    {#each data.rows as row, i (row.id)}
                        {@const image = imageUrl(row.id, row.name, row.formatType)}
                        <tr>
                            <td class="rank">{data.offset + i + 1}</td>
                            <td class="name">
                                <a class="expression" href={"/" + board + "?" + new URLSearchParams({ id: row.id })}>
                                    {#if image}
                                        <img src={image} alt="" width="24" height="24" loading="lazy" />
                                    {:else if row.unicodeName}
                                        <span class="emoji-glyph" aria-hidden="true">{row.id}</span>
                                    {/if}
                                    <span class="expression-name" title={row.unicodeName ?? row.name}>
                                        {row.unicodeName ?? row.name}
                                    </span>
                                    {@render status(row.deleted)}
                                </a>
                            </td>
                            <td class="number">{row.count.toLocaleString()}</td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        {:else if query}
            <p>No {board} match “{query}” on this page.</p>
        {:else if serverOnly}
            <p>No {board} match this filter.</p>
        {:else}
            <p>{resultsPage === 1 ? `No ${board} have been tracked yet.` : "There are no entries on this page."}</p>
        {/if}
        <Pagination page={data.page} totalPages={data.totalPages} totalItems={data.totalItems} href={resultsHref} />
    {:catch}
        <p role="alert">
            Couldn't load these {board}.
            <a href={location.href}>Try again</a>
        </p>
    {/await}
{/if}

<style>
    .filters {
        display: flex;
        padding-inline: 1rem;
        margin-block: 1rem;
        background: var(--surface);
        border: 1px solid var(--line);
        border-radius: 0.35rem;
    }
    .filters:has(input:focus-visible) {
        outline: 2px solid var(--purple);
        outline-offset: 2px;
    }
    .search {
        display: flex;
        align-items: center;
        flex: 1;
        min-width: 0;
        gap: 0.65rem;
        color: var(--muted);
        cursor: text;
    }
    .search:not(:only-child)::after {
        content: "";
        height: 1.5rem;
        margin-right: 1rem;
        border-right: 1px solid var(--line);
    }
    .search input {
        flex: 1;
        min-width: 0;
        min-height: 2.75rem;
        padding: 0;
        border: none;
        outline: none;
    }
    .search input::placeholder {
        color: var(--muted);
    }
    @media (max-width: 520px) {
        .filters {
            flex-direction: column;
        }
        .search:not(:only-child) {
            border-bottom: 1px solid var(--line);
        }
        .search:not(:only-child)::after {
            display: none;
        }
    }
    .expression {
        display: flex;
        align-items: center;
        gap: 0.55rem;
    }
    .expression img {
        flex: none;
        object-fit: contain;
    }
    .expression-name {
        overflow: hidden;
        text-overflow: ellipsis;
    }
    .emoji-glyph {
        flex: none;
        width: 24px;
        font-size: 1.25rem;
        text-align: center;
    }
    .expression-status {
        color: var(--muted);
        font-size: 0.8rem;
        font-weight: normal;
    }
    .sticker-preview {
        display: block;
        width: fit-content;
        max-width: 100%;
        margin-block: 1rem;
    }
    .sticker-preview img {
        display: block;
        max-width: 100%;
        height: auto;
        object-fit: contain;
    }
</style>
