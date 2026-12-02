<script lang="ts">
    import { pageLink } from "./navigation";
    let { hasNext, href = location.href }: { hasNext: boolean; href?: string } = $props();

    const page = $derived(Number(new URL(href).searchParams.get("page") ?? 1));
</script>

{#if page > 1 || hasNext}
    <nav class="pagination" aria-label="Leaderboard pages">
        {#if page > 1}
            <a rel="prev" href={pageLink(page - 1, href)}>Previous</a>
        {/if}
        <span>Page {page.toLocaleString()}</span>
        {#if hasNext}
            <a rel="next" href={pageLink(page + 1, href)}>Next</a>
        {/if}
    </nav>
{/if}
