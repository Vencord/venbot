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
    {#await getXp(page)}
        <p role="status">Loading XP leaderboard…</p>
    {:then data}
        <h2>XP leaderboard</h2>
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
                            <td>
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
        <Pagination hasNext={data.hasNext} />
    {:catch}
        <p role="alert">
            Couldn't load the XP leaderboard. <a href={location.href}>Try again</a>
        </p>
    {/await}
{:else}
    <Expressions board={board === "xp" ? "emojis" : board} />
{/if}
