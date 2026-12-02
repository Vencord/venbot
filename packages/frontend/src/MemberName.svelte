<script lang="ts">
    let { name, avatarUrl, size = 28 }: { name: string; avatarUrl: string | null; size?: number } = $props();
    let failedUrl = $state<string | null>(null);
</script>

<span class="member-name">
    {#if avatarUrl && avatarUrl !== failedUrl}
        <img
            src={avatarUrl}
            alt=""
            width={size}
            height={size}
            loading="lazy"
            onerror={() => {
                failedUrl = avatarUrl;
            }}
        />
    {/if}

    <span class="name" title={name}>{name}</span>
</span>

<style>
    .member-name {
        display: inline-flex;
        align-items: center;
        gap: 0.5rem;
        max-width: 100%;
        vertical-align: middle;
    }

    img {
        border-radius: 50%;
        flex: none;
        object-fit: cover;
    }

    .name {
        overflow: hidden;
        text-overflow: ellipsis;
    }
</style>
