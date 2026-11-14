import type ResourceData from "./resource-data";
import ArchiveFile from "./archive-file";

export default class ResourceEntry {
    readonly data: ResourceData;

    constructor(data: ResourceData) {
        this.data = data;
    }

    archive(): ArchiveFile {
        return new ArchiveFile(this.data.filepath);
    }
}
