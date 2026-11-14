import type ArchiveFile from "./archive-file";
import type RegistryEnum from "./registry-enum";
import type UpstreamData from "./upstream-data";

export default abstract class RegistryOrigin {
    abstract readonly registry: RegistryEnum;
    abstract archive(archive: ArchiveFile): Promise<UpstreamData>;
    abstract tag(id: string, tag: string): Promise<UpstreamData>;
    abstract translate(slug: string): Promise<string>;
    abstract version(id: string, version: string): Promise<UpstreamData[]>;
}
