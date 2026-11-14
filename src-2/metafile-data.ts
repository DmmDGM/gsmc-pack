/** Defines a metafile data object. */
export default interface MetafileData {
    /** The authors of the resource entry. */
    readonly authors: readonly string[];
    /** The description about the resource entry. */
    readonly description: string;
    /** The ID of the resource entry. */
    readonly id: string;
    /** The name of the resource entry. */
    readonly name: string;
    /** The version of the resource entry. */
    readonly version: string;
}
