import { createHash, createPublicKey, randomBytes, randomUUID, verify, type JsonWebKeyInput } from "crypto";

import type { FastifyInstance } from "fastify";

import Config from "~/config";
import { Millis } from "~/constants";
import { BotState, type AstraSession } from "~/db/botState";

const issuer = "https://auth.openai.com";
const resource = "https://api.openai.com/v1";
const redirectUri = new URL(`http://127.0.0.1:${Config.httpServer.port}/auth/astra/callback`);
const registrationClient = "dynamic_agent_client";

interface LoginAttempt {
    state: string;
    nonce: string;
    verifier: string;
    expiresAt: number;
    url: string;
    clientId?: string;
    subject?: string;
}

interface TokenResponse {
    access_token: string;
    refresh_token: string;
    id_token?: string;
    expires_in: number;
    scope: string;
}

let attempt: LoginAttempt | undefined;
let signingIn = false;
let refresh: Promise<string | undefined> | undefined;

export function getAstraLoginUrl() {
    if (signingIn) {
        return;
    }
    if (attempt && attempt.expiresAt > Date.now()) {
        return attempt.url;
    }

    const hostId = (BotState.astraHostId ??= `urn:uuid:${randomUUID()}`);
    const saved = BotState.astraSession;
    const state = randomBytes(32).toString("base64url");
    const nonce = randomBytes(32).toString("base64url");
    const verifier = randomBytes(32).toString("base64url");
    const url = new URL("/api/accounts/authorize", issuer);
    url.search = new URLSearchParams({
        client_id: saved?.clientId ?? registrationClient,
        ext_agent_host_id: hostId,
        response_type: "code",
        redirect_uri: redirectUri.href,
        scope: "openid profile email offline_access resource.invoke chatgpt.tokens.use.direct",
        resource,
        state,
        nonce,
        code_challenge_method: "S256",
        code_challenge: createHash("sha256").update(verifier).digest("base64url")
    }).toString();
    if (!saved) {
        url.searchParams.set("agent_name_hint", "Venbot");
    }

    attempt = {
        state,
        nonce,
        verifier,
        expiresAt: Date.now() + 10 * Millis.MINUTE,
        url: url.href,
        clientId: saved?.clientId,
        subject: saved?.subject
    };

    return attempt.url;
}

async function exchangeToken(params: Record<string, string>) {
    const response = await fetch(`${issuer}/api/accounts/oauth/token`, {
        method: "POST",
        body: new URLSearchParams({ ...params, resource }),
        redirect: "error",
        signal: AbortSignal.timeout(15 * Millis.SECOND)
    });

    if (response.status === 400) {
        const { error } = (await response.json()) as { error?: string };
        switch (error) {
            case "invalid_grant":
            case "invalid_refresh_token":
            case "token_expired":
            case "refresh_token_expired":
            case "refresh_token_invalidated":
            case "refresh_token_reused":
                return;
        }
    }
    if (!response.ok) {
        throw new Error("ChatGPT token exchange failed");
    }

    const tokens = (await response.json()) as TokenResponse;
    if (
        !tokens.access_token ||
        !tokens.refresh_token ||
        !Number.isFinite(tokens.expires_in) ||
        tokens.expires_in <= 0 ||
        !tokens.scope?.split(/\s+/).includes("chatgpt.tokens.use.direct")
    ) {
        throw new Error("ChatGPT plan usage was not granted");
    }

    return tokens;
}

async function verifyIdentity(idToken: string, clientId: string, nonce: string) {
    const [header, payload, signature, extra] = idToken.split(".");
    if (!header || !payload || !signature || extra !== undefined) {
        throw new Error("Invalid ChatGPT ID token");
    }

    const { alg, kid } = JSON.parse(Buffer.from(header, "base64url").toString("utf8")) as {
        alg?: string;
        kid?: string;
    };
    if (alg !== "RS256" || !kid) {
        throw new Error("Unsupported ChatGPT ID token");
    }

    const response = await fetch(`${issuer}/.well-known/jwks.json`, {
        redirect: "error",
        signal: AbortSignal.timeout(15 * Millis.SECOND)
    });
    if (!response.ok) {
        throw new Error("Could not load ChatGPT signing keys");
    }

    const { keys } = (await response.json()) as {
        keys: (JsonWebKeyInput["key"] & { kid?: string; alg?: string; use?: string })[];
    };
    const jwk = keys.find(
        key =>
            key.kid === kid && key.kty === "RSA" && (!key.alg || key.alg === "RS256") && (!key.use || key.use === "sig")
    );
    if (
        !jwk ||
        !verify(
            "RSA-SHA256",
            Buffer.from(`${header}.${payload}`),
            createPublicKey({ key: jwk, format: "jwk" }),
            Buffer.from(signature, "base64url")
        )
    ) {
        throw new Error("Invalid ChatGPT ID token signature");
    }

    const claims = JSON.parse(Buffer.from(payload, "base64url").toString("utf8")) as {
        iss?: string;
        aud?: string | string[];
        azp?: string;
        nonce?: string;
        exp?: number;
        sub?: string;
    };
    const audience = Array.isArray(claims.aud) ? claims.aud : [claims.aud];
    if (
        claims.iss !== issuer ||
        !audience.includes(clientId) ||
        (audience.length > 1 && claims.azp !== clientId) ||
        (claims.azp && claims.azp !== clientId) ||
        claims.nonce !== nonce ||
        typeof claims.exp !== "number" ||
        Date.now() >= claims.exp * Millis.SECOND ||
        typeof claims.sub !== "string" ||
        !claims.sub
    ) {
        throw new Error("Invalid ChatGPT ID token claims");
    }

    return claims.sub;
}

function saveSession(clientId: string, subject: string, tokens: TokenResponse) {
    BotState.astraSession = {
        clientId,
        subject,
        accessToken: tokens.access_token,
        refreshToken: tokens.refresh_token,
        expiresAt: Date.now() + tokens.expires_in * Millis.SECOND
    };
    return tokens.access_token;
}

async function refreshSession(session: AstraSession, refreshToken: string) {
    const tokens = await exchangeToken({
        grant_type: "refresh_token",
        client_id: session.clientId,
        refresh_token: refreshToken
    });
    if (!tokens) {
        BotState.astraSession = { ...session, accessToken: "", refreshToken: undefined, expiresAt: 0 };
        return;
    }

    return saveSession(session.clientId, session.subject, tokens);
}

export async function getAstraAccessToken() {
    const session = BotState.astraSession;
    if (!session) {
        return;
    }
    if (session.expiresAt > Date.now()) {
        return session.accessToken;
    }
    if (session.refreshToken) {
        refresh ??= refreshSession(session, session.refreshToken).finally(() => {
            refresh = undefined;
        });
        return refresh;
    }
}

export function expireAstraAccessToken(token: string) {
    const session = BotState.astraSession;
    if (session?.accessToken === token) {
        BotState.astraSession = { ...session, expiresAt: 0 };
    }
}

export async function finishAstraLogin(callbackUrl: string) {
    const url = URL.parse(callbackUrl.trim());
    if (
        !url ||
        url.origin !== redirectUri.origin ||
        url.pathname !== redirectUri.pathname ||
        url.username ||
        url.password ||
        url.hash
    ) {
        return { status: 400, message: "Paste the full callback URL from the browser’s address bar." };
    }

    const { searchParams } = url;
    if (["state", "code", "client_id", "error"].some(key => searchParams.getAll(key).length > 1)) {
        return { status: 400, message: "Invalid ChatGPT callback URL." };
    }

    const login = attempt;
    if (!login || login.expiresAt <= Date.now() || searchParams.get("state") !== login.state) {
        return { status: 400, message: "This sign-in link has expired or is invalid. Run the Astra command again." };
    }

    if (searchParams.has("error")) {
        attempt = undefined;
        return { status: 400, message: "Sign-in was not completed. Run the Astra command to try again." };
    }

    const code = searchParams.get("code");
    const issuedClient = searchParams.get("client_id");
    const clientId = login.clientId ?? issuedClient;
    if (!code || !clientId || clientId === registrationClient || (issuedClient !== null && issuedClient !== clientId)) {
        return { status: 400, message: "Invalid ChatGPT sign-in response. Paste the full callback URL." };
    }

    attempt = undefined;
    signingIn = true;
    try {
        const tokens = await exchangeToken({
            grant_type: "authorization_code",
            client_id: clientId,
            code,
            code_verifier: login.verifier,
            redirect_uri: redirectUri.href
        });
        if (!tokens?.id_token) {
            return { status: 400, message: "ChatGPT did not complete sign-in. Run the Astra command again." };
        }

        const subject = await verifyIdentity(tokens.id_token, clientId, login.nonce);
        if (login.subject && login.subject !== subject) {
            return { status: 400, message: "Sign in with the same ChatGPT account as before." };
        }

        saveSession(clientId, subject, tokens);
        return { status: 200, message: "ChatGPT is connected. Run the Astra command again." };
    } catch {
        return {
            status: 400,
            message: "Could not complete ChatGPT sign-in. Check that you granted ChatGPT plan usage and try again."
        };
    } finally {
        signingIn = false;
    }
}

export async function registerAstraAuth(server: FastifyInstance) {
    server.get(redirectUri.pathname, { logLevel: "silent" }, async (request, reply) => {
        reply.header("Cache-Control", "no-store").header("Referrer-Policy", "no-referrer").type("text/plain");
        if (request.headers.host !== redirectUri.host) {
            return reply.code(404).send("Not found");
        }

        const result = await finishAstraLogin(new URL(request.url, redirectUri.origin).href);
        return reply.code(result.status).send(result.message);
    });
}
