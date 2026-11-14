import type LoaderEnum from "./loader-enum";
import type RegistryEnum from "./registry-enum";
import type TargetEnum from "./target-enum";

export default interface UpstreamData {
    readonly hash: string;
    readonly id: string;
    readonly loaders: LoaderEnum[];
    readonly registry: RegistryEnum;
    readonly tag: string;
    readonly targets: TargetEnum[];
    readonly url: string;
    readonly versions: string[];
}
