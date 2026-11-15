// Imports
import type ResourceData from "./resource-data";
import type ResourceLoader from "./resource-loader";

export default interface GSMCPackData {
    readonly authors:       readonly string[];
    readonly description:   string;
    readonly environment:   {
        readonly custompack:    ResourceLoader;
        readonly datapack:      ResourceLoader;
        readonly resourcepack:  ResourceLoader;
        readonly shaderpack:    ResourceLoader;
        readonly version:       string;
    };
    readonly name:          string;
    readonly resources:     Readonly<Record<string, ResourceData>>;
    readonly schema:        number;
    readonly version:       string;
}
