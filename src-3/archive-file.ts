import CurseForgeFingerprint from "@meza/curseforge-fingerprint";
import AdmZip from "adm-zip";

export default class ArchiveFile {
    readonly filepath: string;

    constructor(filepath: string) {
        this.filepath = filepath;
    }

    async buffer(): Promise<ArrayBuffer> {
        return await this.file().arrayBuffer();
    }

    entry(entrypath: string): Promise<string> {
        return new Promise<string>((resolve, reject) => {
            new AdmZip(this.filepath).readFileAsync(entrypath, (data, error) => {
                if(data === null) return reject(error);
                return resolve(data.toString());
            });
        });
    }

    async exists(): Promise<boolean> {
        return await this.file().exists();
    }

    file(): Bun.BunFile {
        return Bun.file(this.filepath);
    }

    fingerprint(): number {
        return CurseForgeFingerprint.fingerprint(this.filepath);
    }

    async hash(): Promise<string> {
        return Bun.CryptoHasher.hash("sha1", await this.buffer()).toHex();
    }

    async size(): Promise<number> {
        const stat = await this.file().stat();
        return stat.size;
    }
}
