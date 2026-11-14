import type LoaderEnum from "./loader-enum";
import type TargetEnum from "./target-enum";

export default interface ResourceData {
    readonly filepath: string;
    readonly loader: LoaderEnum;
    readonly target: TargetEnum;
    readonly version: string;
}
