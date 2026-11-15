// Imports
import type ArchiveFile from "../archive-file";
import type UpstreamData from "../upstream-data";
import RegistryDatabase from "../registry-database";
import RegistryIdentifier from "../registry-identifier";

export default class ModrinthRegistry extends RegistryDatabase {
    readonly identifier = RegistryIdentifier.MODRINTH;

    async archive(archive: ArchiveFile): Promise<UpstreamData> {
        
    }

    async lookup(slug: string): Promise<string> {
        
    }

    async tag(id: string, tag: string): Promise<UpstreamData> {
        
    }

    async version(id: string, version: string): Promise<readonly UpstreamData[]> {
        
    }
}
