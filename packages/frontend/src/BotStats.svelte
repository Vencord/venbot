<script lang="ts">
    import { getBot } from "./api";
    const stats = getBot();
</script>

{#await stats}
    <p role="status">Loading bot stats…</p>
{:then bot}
    <dl class="panel stats-list">
        <div>
            <dt>Venbot version</dt>
            <dd><a href={bot.commitUrl}>{bot.version}</a></dd>
        </div>
        <div>
            <dt>Node.js</dt>
            <dd>{bot.nodeVersion}</dd>
        </div>
        <div>
            <dt>Up since</dt>
            <dd>{new Date(bot.startedAt * 1000).toLocaleString()}</dd>
        </div>
        <div>
            <dt>Cached users</dt>
            <dd>{bot.cachedUsers.toLocaleString()}</dd>
        </div>
        <div>
            <dt>Memory usage</dt>
            <dd>{bot.memoryMB.toLocaleString()} MB</dd>
        </div>
    </dl>
{:catch}
    <p role="alert">
        Couldn't load bot stats. <a href="/stats">Try again</a>
    </p>
{/await}
