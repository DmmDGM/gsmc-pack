// Imports
import type LoaderEnum from "./loader-enum";
import type MetafileData from "./metafile-data";
import type TargetEnum from "./target-enum";
import type UpstreamData from "./upstream-data";

/** Defines a resource data object. */
export default interface ResourceData {
    /** The filepath to the archive file. */
    readonly filepath: string;
    /** The preferred loader for the resource entry. */
    readonly loader: LoaderEnum;
    /** The reference to the metafile data object. */
    readonly metafile: MetafileData;
    /** The preferred target for the resource entry. */
    readonly target: TargetEnum;
    /** The reference to the upstream data object. */
    readonly upstream: UpstreamData;
    /** The preferred Minecraft version for the resource entry. */
    readonly version: string;
}
