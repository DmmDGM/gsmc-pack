// Imports
import type GSMCPackCore from "../../gsmcpack-core";

export default async function fetchGET(url: URL, core: GSMCPackCore): Promise<Response> {
    const headers = new Headers();
    headers.append("user-agent", `DmmDGM/gsmc-pack/${core.build()} (dmmdgm@dmmdgm.dev)`);
    
    const config = await core.config();
    for(let i = 0; i < config.fetchMaxRetries; i++) {
        const response = await fetch(url, { headers });
        if(response.status === 429) {
            const timeout = response.headers.get("x-ratelimit-reset");
            if(timeout === null) await Bun.sleep(60000);
            else await Bun.sleep(parseInt(timeout) * 1000 || 60000);
            continue;
        }
        return response;
    }

    throw new Error("Fetch request failed due to ratelimit");
}
