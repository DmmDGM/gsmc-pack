// Imporst
import $fs from "node:fs/promises";
import $path from "node:path";
import ArchiveFile from "./archive-file";

export default class MinecraftClient {
    readonly dirpath: string;
    
    constructor(dirpath: string) {
        this.dirpath = dirpath;
    }
    
    async datapacks(): Promise<readonly ArchiveFile[]> {
        try {
            const subdirpath = $path.resolve(this.dirpath, "datapacks");
            const filenames = await $fs.readdir(subdirpath);
            return filenames.map((filename) => new ArchiveFile($path.resolve(subdirpath, filename)));
        }
        catch { return []; }
    }
    
    async mods(): Promise<readonly ArchiveFile[]> {
        try {
            const subdirpath = $path.resolve(this.dirpath, "mods");
            const filenames = await $fs.readdir(subdirpath);
            return filenames.map((filename) => new ArchiveFile($path.resolve(subdirpath, filename)));
        }
        catch { return []; }
    }
    
    async plugins(): Promise<readonly ArchiveFile[]> {
        try {
            const subdirpath = $path.resolve(this.dirpath, "plugins");
            const filenames = await $fs.readdir(subdirpath);
            return filenames.map((filename) => new ArchiveFile($path.resolve(subdirpath, filename)));
        }
        catch { return []; }
    }
    
    async resourcepacks(): Promise<readonly ArchiveFile[]> {
        try {
            const subdirpath = $path.resolve(this.dirpath, "resourcepacks");
            const filenames = await $fs.readdir(subdirpath);
            return filenames.map((filename) => new ArchiveFile($path.resolve(subdirpath, filename)));
        }
        catch { return []; }
    }
    
    async shaderpacks(): Promise<readonly ArchiveFile[]> {
        try {
            const subdirpath = $path.resolve(this.dirpath, "shaderpacks");
            const filenames = await $fs.readdir(subdirpath);
            return filenames.map((filename) => new ArchiveFile($path.resolve(subdirpath, filename)));
        }
        catch { return []; }
    }
}
