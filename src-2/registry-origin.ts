// Imports
import type ArchiveFile from "./archive-file";
import type RegistryEnum from "./registry-enum";
import type UpstreamData from "./upstream-data";

/** Defines a registry origin. */
export default abstract class RegistryOrigin {
    /** The registry type of the registry origin. */
    abstract readonly registry: RegistryEnum;
    
    /** Fetches the upstream data object for a specific archive file. */
    abstract file(file: ArchiveFile): Promise<UpstreamData>;

    /** Resolves the corresponding registry ID to a slug. */
    abstract slug(slug: string): Promise<string>;

    /** Fetches the upstream data object for a specific registry tag. */
    abstract tag(id: string, tag: string): Promise<UpstreamData>;

    /** Fetches all upstream data objects for a specific Minecraft version. */
    abstract version(id: string, version: string): Promise<readonly UpstreamData[]>;
}
