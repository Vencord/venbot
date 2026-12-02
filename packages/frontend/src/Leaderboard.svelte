<script lang="ts">
    import { getMember, getXp } from "./api";
    import Expressions from "./Expressions.svelte";
    import MemberName from "./MemberName.svelte";
    import { boards, memberLink, page, user } from "./navigation";
    import Pagination from "./Pagination.svelte";

    let { board }: { board: keyof typeof boards } = $props();

    const activeBoard = $derived(user && board === "xp" ? "emojis" : board);
    const profile = user ? getMember(user) : null;
</script>

{#if profile}
    {#await profile}
        <p role="status">Loading member…</p>
    {:then member}
        <section class="panel profile">
            <h2><MemberName name={member.name} avatarUrl={member.avatarUrl} size={48} /></h2>
            <p>Level {member.level} · {member.xp.toLocaleString()} XP</p>

            <label class="xp-progress">
                <progress
                    value={member.xp - member.levelStartXp}
                    max={member.nextLevelXp - member.levelStartXp}
                ></progress>
                <span>{(member.nextLevelXp - member.xp).toLocaleString()} XP to level {member.level + 1}</span>
            </label>

            <a href="/xp">View server leaderboard</a>
        </section>
    {:catch}
        <p role="alert">
            Couldn't load this member. <a href="/xp">Return to the XP leaderboard</a>
        </p>
    {/await}
{/if}

<nav class="board-tabs" aria-label={user ? "Member statistics" : "Leaderboard categories"}>
    {#each Object.entries(boards) as [key, label]}
        {#if !user || key !== "xp"}
            <a
                href={"/" + key + (user ? "?" + new URLSearchParams({ user }) : "")}
                aria-current={key === activeBoard ? "page" : undefined}
            >
                {label}
            </a>
        {/if}
    {/each}
</nav>

{#if board === "xp" && !user}
    <h2>XP leaderboard</h2>

    <form class="member-search" action="/xp" method="get" role="search" aria-label="Member lookup">
        <input
            type="search"
            name="user"
            inputmode="numeric"
            pattern={"[0-9]{17,20}"}
            required
            aria-label="Discord user ID"
            title="Enter a 17 to 20 digit Discord user ID"
            placeholder="Discord user ID"
        />
        <button type="submit">Look up</button>
    </form>

    {#await getXp(page)}
        <p role="status">Loading XP leaderboard…</p>
    {:then data}
        <p class="summary">{data.userCount.toLocaleString()} members · {data.totalXp.toLocaleString()} total XP</p>
        {#if data.rows.length}
            <table>
                <thead>
                    <tr>
                        <th scope="col">Rank</th>
                        <th scope="col">Member</th>
                        <th scope="col" class="number">Level</th>
                        <th scope="col" class="number">XP</th>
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
                            <td class="number">{row.level}</td>
                            <td class="number">{row.xp.toLocaleString()}</td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        {:else}
            <p>{page === 1 ? "No XP has been earned yet." : "There are no members on this page."}</p>
        {/if}
        <Pagination page={data.page} totalPages={data.totalPages} totalItems={data.totalItems} />
    {:catch}
        <p role="alert">
            Couldn't load the XP leaderboard. <a href={location.href}>Try again</a>
        </p>
    {/await}
{:else}
    <Expressions board={board === "xp" ? "emojis" : board} />
{/if}

<style>
    .profile {
        margin-bottom: 1.3rem;
    }
    .profile a {
        display: inline-block;
        margin-top: 0.5rem;
    }
    .xp-progress {
        display: grid;
        gap: 0.35rem;
        margin-block: 0.75rem;
        max-width: 24rem;
    }
    .xp-progress progress {
        width: 100%;
        height: 0.85rem;
        accent-color: var(--aqua);
    }

    .board-tabs {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.2rem 1.35rem;
        border-bottom: 1px solid var(--line);
        margin-bottom: 1.6rem;
    }
    .board-tabs a {
        display: block;
        padding-block: 0.6rem;
        border-bottom: 2px solid transparent;
        color: var(--text);
        font-weight: 600;
        text-decoration: none;
    }
    .board-tabs a[aria-current] {
        color: var(--purple);
        border-color: currentColor;
    }
    .board-tabs a:hover {
        text-decoration: underline;
    }

    .member-search {
        display: flex;
        gap: 0.5rem;
        width: min(100%, 28rem);
        margin-block: 1rem;
    }
    .member-search input {
        flex: 1;
        min-width: 0;
        min-height: 2.75rem;
    }
</style>
