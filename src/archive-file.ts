// Imports
import CurseForgeFingerprinter from "@meza/curseforge-fingerprint";
import ArchiveEntry from "./archive-entry";
import DiskFile from "./disk-file";

export default class ArchiveFile extends DiskFile {
    constructor(filepath: string) {
        super(filepath);
    }

    entry<Schema>(entrypath: string): ArchiveEntry<Schema> {
        return new ArchiveEntry(this, entrypath);
    }

    fingerprint(): number {
        return CurseForgeFingerprinter.fingerprint(this.filepath);
    }
}
