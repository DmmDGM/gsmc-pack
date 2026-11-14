// Imports
import type LoaderEnum from "./loader-enum";
import type ResourceData from "./resource-data";

/** Defines a GSMC Pack data object. */
export default interface GSMCPackData {
    /** The authors of the GSMC Pack. */
    readonly authors: readonly string[];
    /** The description about the GSMC Pack. */
    readonly description: string;
    /** The preferred environment for the GSMC Pack. */
    readonly environment: {
        /** The preferred custompack loader for the GSMC Pack. */
        readonly custompack: LoaderEnum;
        /** The preferred datapack loader for the GSMC Pack. */
        readonly datapack: LoaderEnum;
        /** The preferred resourcepack loader for the GSMC Pack. */
        readonly resourcepack: LoaderEnum;
        /** The preferred shaderpack loader for the GSMC Pack. */
        readonly shaderpack: LoaderEnum;
        /** The preferred Minecraft version for the GSMC Pack. */
        readonly version: string;
    };
    /** The name of the GSMC Pack. */
    readonly name: string;
    /** The resource entries within the GSMC Pack. */
    readonly resources: Readonly<Record<string, ResourceData>>;
    /** The version of the GSMC Pack. */
    readonly version: string;
}
