// Imports
import fingerprinter from "@meza/curseforge-fingerprint";
import AdmZip from "adm-zip";
import ArchiveEntry from "./archive-entry";

/** Defines an archive file. */
export default class ArchiveFile {
    /** The filepath to the archive file. */
    readonly filepath: string;

    /**
     * Creates a new archive file.
     * @param filepath The filepath to the archive file.
     */
    constructor(filepath: string) {
        // Updates instance
        this.filepath = filepath;
    }

    /**
     * Returns the array buffer of the archive file.
     * @returns The array buffer of the archive file.
     */
    async buffer(): Promise<ArrayBuffer> {
        // Reads file
        return await Bun.file(this.filepath).arrayBuffer();
    }

    /**
     * Returns an entry within the archive file.
     * @param entrypath The filepath to the entry.
     * @returns The archive entry.
     */
    entry<Schema>(entrypath: string): ArchiveEntry<Schema> {
        // Creates entry
        return new ArchiveEntry<Schema>(this, new Promise(async (resolve, reject) => {
            new AdmZip(this.filepath).readFileAsync(entrypath, (data, error) => {
                if(data === null) return reject(error);
                return resolve(data.toString());
            });
        }));
    }

    /**
     * Returns whether the archive file exists.
     * @returns True if the archive file exists, false otherwise.
     */
    async exists(): Promise<boolean> {
        // Checks file
        return await Bun.file(this.filepath).exists();
    }

    /**
     * Computes the CurseForge fingerprint of the archive file.
     * @returns The CurseForge fingerprint of the archive file.
     */
    fingerprint(): number {
        // Computes fingerprint
        return fingerprinter.fingerprint(this.filepath);
    }

    /**
     * Computes the SHA-1 hash of the archive file.
     * @returns The SHA-1 hash of the archive file.
     */
    async hash(): Promise<string> {
        // Computes hash
        return Bun.CryptoHasher.hash("sha1", await this.buffer()).toHex();
    }
}
