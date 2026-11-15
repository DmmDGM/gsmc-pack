export default class DiskFile {
    readonly filepath: string;
    
    constructor(filepath: string) {
        this.filepath = filepath;
    }
    
    async buffer(): Promise<ArrayBuffer> {
        return await this.bunfile().arrayBuffer();
    }

    bunfile(): Bun.BunFile {
        return Bun.file(this.filepath);
    }
    
    async check(checksum: string): Promise<boolean> {
        return await this.hash() === checksum;
    }

    async commit<Schema>(json: Schema): Promise<void> {
        await this.bunfile().write(JSON.stringify(json, null, 4));
    }

    async exists(): Promise<boolean> {
        return await this.bunfile().exists();
    }

    async hash(): Promise<string> {
        return Bun.CryptoHasher.hash("sha1", await this.buffer()).toHex();
    }

    async json<Schema>(): Promise<Schema> {
        return await JSON.parse(await this.text()) as Schema;
    }
    
    async link(filepath: string): Promise<void> {
        await Bun.write(filepath, this.bunfile());
    }

    async size(): Promise<number> {
        const stat = await this.bunfile().stat();
        return stat.size;
    }

    async text(): Promise<string> {
        return await this.bunfile().text();
    }

    async toml<Schema>(): Promise<Schema> {
        return Bun.TOML.parse(await this.text()) as Schema;
    }

    async unlink(): Promise<void> {
        await this.bunfile().unlink();
    }

    async write(content: ArrayBuffer | string): Promise<void> {
        await this.bunfile().write(content);
    }
}
