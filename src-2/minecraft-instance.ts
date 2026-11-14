// Imports
import ArchiveFile from "./archive-file";

/** Defines a Minecraft instance. */
export default class MinecraftInstance {
    readonly dirpath: string;

    constructor(dirpath: string) {
        this.dirpath = dirpath; 
    }

    async datapacks(): Promise<readonly ArchiveFile[]> {}
    async mods(): Promise<readonly ArchiveFile[]> {}
    async plugins(): Promise<readonly ArchiveFile[]> {}
    async shaderpacks(): Promise<readonly ArchiveFile[]> {}
    async resourcepacks(): Promise<readonly ArchiveFile[]> {}
}
