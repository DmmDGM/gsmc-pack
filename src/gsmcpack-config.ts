// Imports
import $path from "node:path";
import DiskFile from "./disk-file";

export default class GSMCPackConfig {
    readonly dirpath: string;

    constructor(dirpath: string) {
        this.dirpath = dirpath;
    }

    async cfkey(): Promise<string> {
        return await this.file("curseforge.key").text();
    }

    file(filepath: string): DiskFile {
        return new DiskFile($path.resolve(this.dirpath, filepath));
    }
}
