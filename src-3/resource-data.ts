import type LoaderEnum from "./loader-enum";
import type MetafileData from "./metafile-data";
import type TargetEnum from "./target-enum";
import type UpstreamData from "./upstream-data";

export default interface ResourceData {
    readonly filepath: string;
    readonly loader: LoaderEnum;
    readonly metafile: MetafileData;
    readonly target: TargetEnum;
    readonly upstream: UpstreamData;
    readonly version: string;
}
