// Imports
import type ArchiveFile from "./archive-file";
import AdmZip from "adm-zip";

export default class ArchiveEntry<Schema> {
    readonly archive:   ArchiveFile;
    readonly entrypath: string;

    constructor(archive: ArchiveFile, entrypath: string) {
        this.archive    = archive;
        this.entrypath  = entrypath;
    }

    async json(): Promise<Readonly<Schema>> {
        return JSON.parse(await this.text()) as Readonly<Schema>; 
    }

    text(): Promise<string> {
        return new Promise((resolve, reject) => {
            new AdmZip(this.archive.filepath).readFileAsync(this.entrypath, (data, error) => {
                if(data === null) return reject(error);
                return resolve(data.toString());
            });
        });
    }

    async toml(): Promise<Readonly<Schema>> {
        return Bun.TOML.parse(await this.text()) as Readonly<Schema>;
    }
}
