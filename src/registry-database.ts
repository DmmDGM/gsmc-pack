// Imports
import type ArchiveFile from "./archive-file";
import type GSMCPackConfig from "./gsmcpack-config";
import type RegistryIdentifier from "./registry-identifier";
import type UpstreamData from "./upstream-data";

export default abstract class RegistryDatabase {
    abstract readonly identifier: RegistryIdentifier;
    readonly config: GSMCPackConfig;

    constructor(config: GSMCPackConfig) {
        this.config = config;
    }

    abstract archive(archive: ArchiveFile): Promise<UpstreamData>;
    abstract lookup(slug: string): Promise<string>;
    abstract tag(id: string, tag: string): Promise<UpstreamData>;
    abstract version(id: string, version: string): Promise<readonly UpstreamData[]>;
}
