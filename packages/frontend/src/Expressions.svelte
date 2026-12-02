<script lang="ts">
    import type { ExpressionBoard } from "venbot/src/http/stats";

    import { getExpressions, getExpressionUsers } from "./api";
    import MemberName from "./MemberName.svelte";
    import { boards, memberLink, page, params, user } from "./navigation";
    import Pagination from "./Pagination.svelte";

    let { board }: { board: ExpressionBoard } = $props();
    const id = params.get("id");

    let input = $state(params.get("q") ?? "");
    let resultsHref = $state(location.href);
    const resultsParams = $derived(new URL(resultsHref).searchParams);
    const query = $derived(resultsParams.get("q") ?? "");
    const resultsPage = $derived(Number(resultsParams.get("page") ?? 1));

    $effect(() => {
        const term = input.trim();
        if (term === query.trim()) {
            return;
        }

        const timer = setTimeout(() => {
            const url = new URL(location.href);

            url.searchParams.delete("page");
            if (term) {
                url.searchParams.set("q", term);
            } else {
                url.searchParams.delete("q");
            }

            history.replaceState(history.state, "", url);
            resultsHref = url.href;
        }, 200);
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
        <h2>{data.name} {@render status(data.deleted)}</h2>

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
                            <td>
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
        <Pagination hasNext={data.hasNext} />
    {:catch}
        <p role="alert">
            Couldn't load these members. <a href={location.href}>Try again</a>
        </p>
    {/await}
{:else}
    <h2>Most-used {board}</h2>
    <input
        class="expression-search"
        type="search"
        aria-label={`Search ${board}`}
        placeholder={`Search ${board}…`}
        maxlength="128"
        bind:value={input}
    />
    {#await getExpressions(board, resultsPage, user, query)}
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
                            <td>
                                <a class="expression" href={"/" + board + "?" + new URLSearchParams({ id: row.id })}>
                                    {#if image}<img src={image} alt="" width="24" height="24" loading="lazy" />{/if}
                                    {row.name}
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
        {:else}
            <p>{resultsPage === 1 ? `No ${board} have been tracked yet.` : "There are no entries on this page."}</p>
        {/if}
        <Pagination hasNext={data.hasNext} href={resultsHref} />
    {:catch}
        <p role="alert">
            Couldn't load these {board}.
            <a href={location.href}>Try again</a>
        </p>
    {/await}
{/if}
