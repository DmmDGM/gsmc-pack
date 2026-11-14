// Imports
import type LoaderEnum from "./loader-enum";
import type RegistryEnum from "./registry-enum";
import type TargetEnum from "./target-enum";

/** Defines an upstream data object. */
export default interface UpstreamData {
    /** The SHA-1 hash of the archive file. */
    readonly hash: string;
    /** The registry ID of the upstream data object. */
    readonly id: string;
    /** The supported loaders for the resource entry. */
    readonly loaders: readonly LoaderEnum[];
    /** The registry origin of the upstream data object. */
    readonly registry: RegistryEnum;
    /** The registry tag of the upstream data object. */
    readonly tag: string;
    /** The supported targets for the resource entry. */
    readonly targets: readonly TargetEnum[];
    /** The download URL to the archive file. */
    readonly url: string;
    /** The supported Minecraft versions for the resource entry. */
    readonly versions: readonly string[];
}
