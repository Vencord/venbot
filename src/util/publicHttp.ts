import { lookup } from "node:dns";
import { get as httpGet, IncomingMessage } from "node:http";
import { get as httpsGet } from "node:https";
import { BlockList, isIP, LookupFunction } from "node:net";

const reserved = new BlockList();
for (const [network, bits] of [
    ["0.0.0.0", 8],
    ["10.0.0.0", 8],
    ["100.64.0.0", 10],
    ["127.0.0.0", 8],
    ["169.254.0.0", 16],
    ["172.16.0.0", 12],
    ["192.0.0.0", 24],
    ["192.0.2.0", 24],
    ["192.88.99.0", 24],
    ["192.168.0.0", 16],
    ["198.18.0.0", 15],
    ["198.51.100.0", 24],
    ["203.0.113.0", 24],
    ["224.0.0.0", 3]
] as const) {
    reserved.addSubnet(network, bits);
}
reserved.addSubnet("2001::", 23, "ipv6");
reserved.addSubnet("2001:db8::", 32, "ipv6");
reserved.addSubnet("2002::", 16, "ipv6");
reserved.addSubnet("3fff::", 20, "ipv6");

function isPublicAddress(address: string, family: number) {
    if (family === 4) {
        return !reserved.check(address, "ipv4");
    }

    return /^[23][\da-f]{3}:/i.test(address) && !reserved.check(address, "ipv6");
}

const lookupPublic: LookupFunction = (hostname, options, callback) => {
    lookup(hostname, { ...options, all: true }, (error, addresses) => {
        if (error) {
            callback(error, []);
            return;
        }

        const allowed = addresses.filter(({ address, family }) => isPublicAddress(address, family));
        if (!allowed.length) {
            callback(new Error("Host has no public IP address"), []);
        } else if (options.all) {
            callback(null, allowed);
        } else {
            callback(null, allowed[0].address, allowed[0].family);
        }
    });
};

// Only connect to public addresses, including when DNS returns multiple results.
export async function getPublicUrl(url: URL, signal: AbortSignal) {
    if (!["http:", "https:"].includes(url.protocol) || url.username || url.password) {
        throw new Error("Expected a public HTTP or HTTPS URL");
    }

    const hostname = url.hostname.replace(/^\[|\]$/g, "");
    const family = isIP(hostname);
    if (family && !isPublicAddress(hostname, family)) {
        throw new Error("Expected a public IP address");
    }

    const get = url.protocol === "https:" ? httpsGet : httpGet;
    return new Promise<IncomingMessage>((resolve, reject) => {
        get(
            url,
            {
                headers: { "User-Agent": "Venbot" },
                lookup: lookupPublic,
                agent: false,
                signal
            },
            resolve
        ).on("error", reject);
    });
}
