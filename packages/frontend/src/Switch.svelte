<script lang="ts">
    interface Props {
        label: string;
        checked: boolean;
        onchange: (checked: boolean) => void;
    }

    let { label, checked, onchange }: Props = $props();
</script>

<button type="button" role="switch" aria-checked={checked} onclick={() => onchange(!checked)}>
    {label}
    <span aria-hidden="true"></span>
</button>

<style>
    button {
        display: inline-flex;
        align-items: center;
        justify-content: space-between;
        gap: 0.75rem;
        min-height: 2.75rem;
        padding: 0;
        background: transparent;
        border: none;
        color: var(--text);
        font-size: 0.9375rem;
        font-weight: 500;
    }
    button:hover {
        color: var(--blue);
    }
    button:focus-visible {
        outline: none;
    }
    button:focus-visible span {
        outline: 2px solid var(--purple);
        outline-offset: 3px;
    }

    span {
        display: flex;
        align-items: center;
        flex: none;
        width: 2.25rem;
        height: 1.25rem;
        padding: 0.1875rem;
        border-radius: 1rem;
        background: var(--line);
    }
    span::before {
        content: "";
        box-sizing: border-box;
        width: 0.875rem;
        height: 0.875rem;
        border-radius: 50%;
        background: var(--text);
    }
    button[aria-checked="true"] span {
        background: var(--blue);
    }
    button[aria-checked="true"] span::before {
        background: var(--surface);
        transform: translateX(1rem);
    }

    @media (forced-colors: active) {
        span {
            outline: 1px solid ButtonText;
        }
        span::before {
            border: 0.4375rem solid ButtonText;
        }
    }

    @media (prefers-reduced-motion: no-preference) {
        span {
            transition: background-color 160ms;
        }
        span::before {
            transition:
                transform 160ms,
                background-color 160ms;
        }
    }
</style>
