// Imports
import type ArchiveFile from "./archive-file";

/** Defines an archive entry. */
export default class ArchiveEntry<Schema> {
    /** The body of the archive entry. */
    readonly body: Promise<string>;
    /** The reference to the archive file. */
    readonly file: ArchiveFile;

    /**
     * Creates a new archive entry.
     * @param file The reference to the archive file.
     * @param body The body of the archive entry.
     */
    constructor(file: ArchiveFile, body: Promise<string>) {
        // Updates instance
        this.body = body;
        this.file = file;
    }

    /**
     * Parses the archive entry as JSON.
     * @returns The parsed JSON of the archive entry.
     */
    async json(): Promise<Schema> {
        // Parses body
        return JSON.parse(await this.body) as Schema;
    }

    /**
     * Parses the archive entry as text.
     * @returns The parsed text of the archive entry.
     */
    async text(): Promise<string> {
        // Parses body
        return await this.body;
    }

    /**
     * Parses the archive entry as TOML.
     * @returns The parsed TOML of the archive entry.
     */
    async toml(): Promise<Schema> {
        // Parses body
        return Bun.TOML.parse(await this.body) as Schema;
    }
}
