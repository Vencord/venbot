<script lang="ts">
    import mascot from "venbot/assets/emojis/vennie.png";

    import BotStats from "./BotStats.svelte";
    import Leaderboard from "./Leaderboard.svelte";
    import { boards } from "./navigation";

    const path = location.pathname.slice(1);
    const isHome = path === "";
    const board = Object.hasOwn(boards, path) ? (path as keyof typeof boards) : "xp";
    const linkResult = document.querySelector<HTMLTemplateElement>("#link-result");
    const isLink = Boolean(linkResult) || path === "github/callback";
    const linked = linkResult?.dataset.status === "200";
    const isStats = path === "stats";
    const title = {
        "": "Venbot",
        stats: "Bot stats",
        ...boards
    }[path];
    const pageTitle = isLink ? "GitHub account linking" : title;
</script>

<svelte:head>
    <title>{isHome ? "Venbot" : `${pageTitle} | Venbot`}</title>
</svelte:head>

<header>
    <nav class="wrap site-nav" aria-label="Main navigation">
        <a class="brand" href="/" aria-label="Venbot home">
            <img src={mascot} alt="" width="34" height="34" />
            Venbot
        </a>
        <div class="nav-links">
            <a href="/" aria-current={isHome ? "page" : undefined}>Home</a>
            <a href="/xp" aria-current={Object.hasOwn(boards, path) ? "page" : undefined}>Leaderboards</a>
            <a href="/stats" aria-current={isStats ? "page" : undefined}>Bot stats</a>
        </div>
    </nav>
</header>

<main class="wrap">
    {#if isLink}
        <h1>GitHub account linking</h1>
        <section class="panel result">
            <h2>{linked ? "Account linked" : "Couldn't complete linking"}</h2>
            <p>{linkResult?.content.textContent ?? "Open the authorization link Venbot sent you in Discord."}</p>
        </section>
    {:else if isStats}
        <h1>Bot stats</h1>
        <BotStats />
    {:else}
        {#if isHome}
            <div class="intro">
                <img src={mascot} alt="" width="76" height="76" />
                <div>
                    <h1>Venbot</h1>
                    <p>
                        The community bot for the <a href="https://discord.gg/D9uwnFnqmd">Vencord Discord server</a>
                    </p>
                </div>
            </div>
        {:else}
            <h1>Server leaderboards</h1>
        {/if}
        <Leaderboard {board} />
    {/if}
</main>

<footer>
    <div class="wrap">
        <a href="/source">Source code</a>
        <a href="https://vencord.dev">Vencord</a>
    </div>
</footer>
