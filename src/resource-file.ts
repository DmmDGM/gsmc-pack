// Imports
import type ResourceData from "./resource-data";
import ArchiveFile from "./archive-file";

export default class ResourceFile extends ArchiveFile implements ResourceData {
    static data(data: ResourceData): ResourceData {
        return {
            filepath:   data.filepath,
            loader:     data.loader,
            type:       data.type,
            url:        data.url,
            version:    data.version
        };
    }

    readonly checksum:  string;
    readonly loader:    ResourceData["loader"];
    readonly type:      ResourceData["type"];
    readonly url:       ResourceData["url"];
    readonly version:   ResourceData["version"];

    constructor(checksum: string, data: ResourceData) {
        super(data.filepath);

        this.checksum   = checksum;
        this.loader     = data.loader;
        this.type       = data.type;
        this.url        = data.url;
        this.version    = data.version;
    }

    data(): ResourceData {
        return ResourceFile.data(this);
    }

    async verify(): Promise<boolean> {
        return await this.check(this.checksum);
    }
}
