import type LoaderEnum from "./loader-enum";
import type ResourceData from "./resource-data";

export default interface GSMCPackData {
    readonly authors: readonly string[];
    readonly description: string;
    readonly environment: {
        readonly custompack: LoaderEnum;
        readonly datapack: LoaderEnum;
        readonly resourcepack: LoaderEnum;
        readonly shaderpack: LoaderEnum;
        readonly version: string;
    };
    readonly name: string;
    readonly resources: Readonly<Record<string, ResourceData>>;
    readonly version: string;
}
