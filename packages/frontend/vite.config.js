import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vite";

const proxy = {
    "/api": "http://127.0.0.1:8152",
    "/source": "http://127.0.0.1:8152"
};

export default defineConfig({
    plugins: [svelte()],
    build: {
        outDir: "../../dist/frontend",
        emptyOutDir: true
    },
    server: {
        fs: {
            allow: ["src", "index.html", "node_modules/.vite", "../../assets/emojis/vennie.png"]
        },
        proxy: process.env.VENBOT_VITE ? undefined : proxy
    }
});
