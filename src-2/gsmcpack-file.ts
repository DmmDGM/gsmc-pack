// Imports
import type GSMCPackData from "./gsmcpack-data";
import LoaderEnum from "./loader-enum";
import ResourceEntry from "./resource-entry";

/** Defines a GSMC Pack file. */
export default class GSMCPackFile {
    /**
     * Generates the default GSMC Pack data object.
     * @returns The default GSMC Pack data object.
     */
    static init(): GSMCPackData {
        // Inits data
        return {
            authors: [],
            description: "",
            environment: {
                custompack: LoaderEnum.CUSTOMPACK,
                datapack: LoaderEnum.DATAPACK,
                resourcepack: LoaderEnum.RESOURCEPACK,
                shaderpack: LoaderEnum.SHADERPACK,
                version: "26.1"
            },
            name: "my-pack",
            resources: {},
            version: "0.0.0"
        };
    }

    /** The filepath to the GSMC Pack file. */
    readonly filepath: string;
    
    /**
     * Creates a new GSMC Pack file.
     * @param filepath The filepath to the GSMC Pack file.
     */
    constructor(filepath: string) {
        // Updates instance
        this.filepath = filepath;
    }

    /**
     * Returns whether the GSMC Pack file exists.
     * @returns True if the GSMC Pack file exists, false otherwise.
     */
    async exists(): Promise<boolean> {
        // Checks file
        return await Bun.file(this.filepath).exists();
    }

    /**
     * Lists the resource entries in the GSMC Pack file.
     * @returns The resource entries.
     */
    async list(): Promise<Readonly<Record<string, ResourceEntry>>> {
        // Lists resources
        const { resources } = await this.read();
        return Object.fromEntries(
            Object.entries(resources)
                .map(([ hash, data ]) => [ hash, new ResourceEntry(data) ])
        );
    }

    /**
     * Reads the content from the GSMC Pack file.
     * @returns The GSMC Pack data object.
     */
    async read(): Promise<GSMCPackData> {
        // Reads file
        return await Bun.file(this.filepath).json();
    }

    /**
     * Writes the content to the GSMC Pack file.
     * @param data The GSMC Pack data object.
     */
    async write(data: GSMCPackData): Promise<void> {
        // Writes file
        await Bun.file(this.filepath).write(JSON.stringify(data, null, 4));
    }
}
