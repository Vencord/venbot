import { gitCommitHash, gitRemote } from "__gitData__";

import { Vaius } from "~/Vaius";

export function getBotStats() {
    return {
        version: gitCommitHash.slice(0, 7),
        commitUrl: `${gitRemote}/commit/${gitCommitHash}`,
        nodeVersion: process.version,
        startedAt: Math.floor(Date.now() / 1000 - process.uptime()),
        cachedUsers: Vaius.users.size,
        memoryMB: Math.round(process.memoryUsage().rss / 1024 / 1024)
    };
}
