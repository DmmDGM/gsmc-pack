// Imports
import type DownloadInit from "./download-init";
import type DownloadSession from "./download-session";
import { resolve as resolvePath } from "node:path";

/** Defines a download file. */
export default class DownloadFile {
    /** The settle promise of the download file. */
    private readonly _promise: Promise<void>;
    /** The reference to the download init object. */
    readonly init: DownloadInit;
    /** The reference to the download session. */
    readonly session: DownloadSession;

    /**
     * Creates a new download file.
     * @param session The reference to the download session.
     * @param init The reference to the download init object.
     * @param promise The settle promise of the download file.
     */
    constructor(session: DownloadSession, init: DownloadInit, promise: Promise<void>) {
        // Updates instance
        this._promise = promise;
        this.init = init;
        this.session = session;
    }

    /**
     * Returns the array buffer of the download file.
     * @returns The array buffer of the download file.
     */
    async buffer(): Promise<ArrayBuffer> {
        // Reads file
        return await Bun.file(this.filepath()).arrayBuffer();
    }

    /**
     * Copies the download file to an actual file.
     * @param filepath The filepath to the actual file.
     */
    async copy(filepath: string): Promise<void> {
        // Copies file
        await Bun.write(filepath, Bun.file(this.filepath()));
    }

    /**
     * Resolves the filepath to the download file.
     * @returns The filepath to the download file.
     */
    filepath(): string {
        // Resolves path
        return resolvePath(this.init.dirpath, this.init.filename);
    }

    /**
     * Computes the SHA-1 hash of the download file.
     * @returns The SHA-1 hash of the download file.
     */
    async hash(): Promise<string> {
        // Computes hash
        return Bun.CryptoHasher.hash("sha1", await this.buffer()).toHex();
    }

    /**
     * Awaits for the download file to settle.
     */
    async settle(): Promise<void> {
        // Awaits proise
        await this._promise;
    }

    /**
     * Computes the currently downloaded size of the download file.
     * @returns The currently downloaded size of the download file.
     */
    async size(): Promise<number> {
        // Computes size
        try {
            const stat = await Bun.file(this.filepath()).stat();
            return stat.size;
        }
        catch {
            return 0;
        }
    }

    /**
     * Computes the total download size of the download file.
     * @returns The total download size of the download file.
     */
    total(): number {
        // Computes total
        return this.init.total;
    }
}
