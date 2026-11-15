// Imports
import type ArchiveFile from "./archive-file";
import type GSMCPackCore from "./gsmcpack-core";
import type RegistryIdentifier from "./registry-identifier";
import type UpstreamData from "./upstream-data";

export default abstract class RegistryDatabase {
    abstract readonly identifier: RegistryIdentifier;
    readonly core: GSMCPackCore;

    constructor(core: GSMCPackCore) {
        this.core = core;
    }

    abstract archive(archive: ArchiveFile): Promise<UpstreamData>;
    abstract lookup(slug: string): Promise<string>;
    abstract tag(id: string, tag: string): Promise<UpstreamData>;
    abstract version(id: string, version: string): Promise<readonly UpstreamData[]>;
}
