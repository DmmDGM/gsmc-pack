// Imports
import type GSMCPackConfig from "./gsmcpack-config";
import $path from "node:path";
import DiskFile from "./disk-file";
import { version } from "../package.json";

export default class GSMCPackCore {
    readonly dirpath: string;

    constructor(dirpath: string) {
        this.dirpath = dirpath;
    }

    build(): string {
        return version;
    }

    async cfkey(): Promise<string> {
        return await this.file("curseforge.key").text();
    }

    async config(): Promise<GSMCPackConfig> {
        try { return await this.file("config.json").json() as GSMCPackConfig; }
        catch { return this.initconfig(); }
    }

    
    file(filepath: string): DiskFile {
        return new DiskFile($path.resolve(this.dirpath, filepath));
    }

    initconfig(): GSMCPackConfig {
        return {
            fetchMaxRetries: 5
        };
    }
}
