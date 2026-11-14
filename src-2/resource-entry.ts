// Imports
import type ResourceData from "./resource-data";
import ArchiveFile from "./archive-file";

/** Defines a resource entry. */
export default class ResourceEntry {
    /** The reference to the resource data object. */
    readonly data: ResourceData;
    /** The reference to the archive file. */
    readonly file: ArchiveFile;
    
    /**
     * Creates a new resource entry.
     * @param data The reference to the resource data object.
     */
    constructor(data: ResourceData) {
        // Updates instance
        this.data = data;
        this.file = new ArchiveFile(this.data.filepath);
    }
}
