import type GSMCPackData from "./gsmcpack-data";
import LoaderEnum from "./loader-enum";
import ResourceEntry from "./resource-entry";

export default class GSMCPackFile {
    static init(): GSMCPackData {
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
            name: "my-gsmc-pack",
            resources: {},
            version: "0.0.0"
        }
    }

    readonly filepath: string;

    constructor(filepath: string) {
        this.filepath = filepath;
    }

    async exists(): Promise<boolean> {
        return await this.file().exists();
    }

    file(): Bun.BunFile {
        return Bun.file(this.filepath);
    }

    async list(): Promise<Readonly<Record<string, ResourceEntry>>> {
        const { resources } = await this.read();
        return Object.fromEntries(
            Object.entries(resources)
                .map(([ hash, data ]) => [ hash, new ResourceEntry(data) ]
            )
        );
    }

    async read(): Promise<GSMCPackData> {
        return await this.file().json();
    }

    async write(data: GSMCPackData): Promise<void> {
        await this.file().write(JSON.stringify(data, null, 4));
    }
}