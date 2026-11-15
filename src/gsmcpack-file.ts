// Imports
import type GSMCPackData from "./gsmcpack-data";
import DiskFile from "./disk-file";
import ResourceFile from "./resource-file";
import ResourceLoader from "./resource-loader";

export default class GSMCPackFile extends DiskFile implements GSMCPackData {
    static data(data: GSMCPackData): GSMCPackData {
        return {
            authors:        data.authors,
            description:    data.description,
            environment:    data.environment,
            name:           data.name,
            resources:      data.resources,
            schema:         data.schema,
            version:        data.version
        };
    }

    static async load(filepath: string): Promise<GSMCPackFile> {
        const data = await Bun.file(filepath).json() as GSMCPackData;
        return new GSMCPackFile(filepath, data);
    }

    static new(filepath: string): GSMCPackFile {
        const data = GSMCPackFile.template();
        return new GSMCPackFile(filepath, data);
    }

    static async save(filepath: string, data: GSMCPackData): Promise<void> {
        const json = GSMCPackFile.data(data);
        await Bun.write(filepath, JSON.stringify(json, null, 4));
    }

    static template(): GSMCPackData {
        return {
            authors:        [],
            description:    "",
            environment:    {
                custompack:     ResourceLoader.CUSTOMPACK,
                datapack:       ResourceLoader.DATAPACK,
                resourcepack:   ResourceLoader.RESOURCEPACK,
                shaderpack:     ResourceLoader.SHADERPACK,
                version:        "26.3"
            },
            name:           "my-gsmc-pack",
            resources:      {},
            schema:         1,
            version:        "0.0.0"
        };
    }

    static async use(filepath: string): Promise<GSMCPackFile> {
        try { return await GSMCPackFile.load(filepath); }
        catch { return GSMCPackFile.new(filepath); }
    }
    
    readonly authors:       GSMCPackData["authors"];
    readonly description:   GSMCPackData["description"];
    readonly environment:   GSMCPackData["environment"];
    readonly name:          GSMCPackData["name"];
    readonly resources:     GSMCPackData["resources"];
    readonly schema:        GSMCPackData["schema"];
    readonly version:       GSMCPackData["version"];
    
    constructor(filepath: string, data: GSMCPackData) {
        super(filepath);

        this.authors        = data.authors;
        this.description    = data.description;
        this.environment    = data.environment;
        this.name           = data.name;
        this.resources      = data.resources;
        this.schema         = data.schema;
        this.version        = data.version;
    }

    data(): GSMCPackData {
        return GSMCPackFile.data(this);
    }

    list(): readonly ResourceFile[] {
        const entries = Object.entries(this.resources);
        return entries.map(([ checksum, data ]) => new ResourceFile(checksum, data));
    }
}
