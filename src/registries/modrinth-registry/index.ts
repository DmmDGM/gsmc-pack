// Imports
import type ArchiveFile from "../../archive-file";
import type UpstreamData from "../../upstream-data";
import fetchGET from "./fetchGET";
import RegistryDatabase from "../../registry-database";
import RegistryIdentifier from "../../registry-identifier";

export default class ModrinthRegistry extends RegistryDatabase {
    readonly identifier = RegistryIdentifier.MODRINTH;

    async archive(archive: ArchiveFile): Promise<UpstreamData> {
        const hash = await archive.hash();

        const url = new URL(`https://api.modrinth.com/v2/version_file/${hash}`);
        const response = await fetchGET(url, this.core);
        if(!response.ok) throw new Error(`Failed to fetch upstream from Modrinth`);

        const project = await response.json() as {
            readonly files: readonly {
                readonly hashes: { readonly sha1: string; };
                readonly primary: boolean;
                readonly url: string;
            }[];
            readonly game_versions: readonly string[];
            readonly id: string;
            readonly loaders: readonly string[];
            readonly project_id: string;
        };
    }

    async lookup(slug: string): Promise<string> {
        const url = new URL(`https://api.modrinth.com/v2/project/${slug}/check`);

        const response = await fetchGET(url, this.core);
        if(!response.ok) throw new Error(`Failed to lookup slug '${slug}' on Modrinth`);

        const match = await response.json() as { readonly id: string; };
        return match.id;
    }

    async tag(id: string, tag: string): Promise<UpstreamData> {
        
    }

    async version(id: string, version: string): Promise<readonly UpstreamData[]> {
        
    }
}
