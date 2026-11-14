// Imports
import type DownloadInit from "./download-init";
import { mkdtemp as makeTemporaryDirectory, rmdir as removeDirectory } from "node:fs/promises";
import { tmpdir as getTemporaryDirectory } from "node:os";
import { resolve as resolvePath } from "node:path";
import DownloadFile from "./download-file";

/** Defines a download session. */
export default class DownloadSession {
    /** Creates a new download session. */
    static async download(parallel: number, urls: readonly string[]): Promise<DownloadSession> {
        // Creates dirpath
        const tmppath = resolvePath(getTemporaryDirectory(), "gsmc-pack-");
        const dirpath = await makeTemporaryDirectory(tmppath);

        // Prepares download
        try {
            // Initializes downloads
            const inits: DownloadInit[] = [];
            for(const url of urls) {
                // Fetches head response
                const response = await fetch(url, { method: "HEAD" });
                if(!response.ok) throw new Error("Invalid URL");

                // Parses total
                const total = Number(response.headers.get("content-length"));
                if(isNaN(total)) throw new Error("Invalid 'content-length' header");
                
                // Parses filename
                const filename = decodeURIComponent(response.url).split("/").at(-1) ?? null;
                if(filename === null) throw new Error("Invalid filename");

                // Creates init
                const init: DownloadInit = { dirpath, filename, total, url };
                inits.push(init);

                // Prevents rate limit
                await Bun.sleep(125);
            }

            // Creates session
            return new DownloadSession(parallel, dirpath, inits);
        }

        // Cleans up
        catch(error) {
            await removeDirectory(dirpath);
            throw error;
        }
    }

    /** The finished downloads in the download session. */
    private readonly _files: Record<string, DownloadFile>;
    /** The ongoing downloads in the download session. */
    private readonly _jobs: Set<DownloadFile>;
    /** The settle promise for the download session. */
    private readonly _promise: Promise<void>;
    /** The pending downloads in the download session. */
    private readonly _queue: DownloadInit[];
    /** The settle resolve for the download session. */
    private readonly _resolve: () => void;
    /** The dirpath to the download entries. */
    readonly dirpath: string;
    /** The references to the download init objects. */
    readonly inits: readonly DownloadInit[];
    /** The number of parallel downloads in the download session. */
    readonly parallel: number;

    /**
     * Creates a new download session.
     * @param parallel The number of parallel downloads in the download session.
     * @param dirpath The dirpath to the download entries.
     * @param inits The refereces to the download init objects.
     */
    private constructor(parallel: number, dirpath: string, inits: readonly DownloadInit[]) {
        // Checks parallel
        if(parallel < 1) throw new Error("Must have at least 1 parallel at a time");

        // Creates promise
        const { promise, resolve } = Promise.withResolvers<void>();
 
        // Updates instance
        this._files = {};
        this._jobs = new Set();
        this._promise = promise;
        this._queue = inits.toSorted((a, b) => a.total - b.total);
        this._resolve = resolve;
        this.dirpath = dirpath;
        this.inits = inits;
        this.parallel = parallel;

        // Starts downloads
        for(let i = 0; i < parallel; i++) this.advance(null);
    }

    /**
     * Advances the download session.
     * @param file The finished download file.
     */
    private async advance(file: DownloadFile | null): Promise<void> {
        // Removes finished
        if(file !== null) {
            const hash = await file.hash();
            this._jobs.delete(file);
            this._files[hash] = file;
        }

        // Starts next
        if(this._queue.length > 0) {
            // Creates job
            const { promise, resolve } = Promise.withResolvers<void>();
            const job = new DownloadFile(this, this._queue.pop()!, promise);
            this._jobs.add(job);

            // Creates response
            const response = await fetch(job.init.url);
            await Bun.write(Bun.file(job.filepath()), response);
            resolve();

            // Advances queue
            this.advance(job);
        }

        // Settles session
        if(this._jobs.size === 0) this._resolve();
    }

    /**
     * Cleans up the download session after it has been settled.
     */
    async clean(): Promise<void> {
        // Deletes directory
        await this.settle();
        await removeDirectory(this.dirpath);
    }

    /**
     * Returns the finished downloads in the download session.
     * @returns The finished downloads in the download session.
     */
    files(): Readonly<Record<string, DownloadFile>> {
        // Returns files
        return { ...this._files };
    }

    /**
     * Returns the ongoing downloads in the download session.
     * @returns The ongoing downloads in the download session.
     */
    jobs(): ReadonlySet<DownloadFile> {
        // Returns jobs
        return new Set(this._jobs);
    }

    /**
     * Returns the pending downloads in the download session.
     * @returns The pending downloads in the download session.
     */
    queue(): readonly DownloadInit[] {
        // Returns queue
        return [ ...this._queue ];
    }

    /**
     * Awaits for the download session to settle.
     */
    async settle(): Promise<void> {
        // Awaits promise
        await this._promise;
    }

    /**
     * Computes the currently downloaded size of the download session.
     * @returns The currently downloaded size of the download session.
     */
    async size(): Promise<number> {
        // Computes size
        let size = 0;
        for(const hash in this._files) size += this._files[hash].total();
        for(const job of this._jobs) size += await job.size();
        return size;
    }

    /**
     * Computes the total download size of the download session.
     * @returns The total download size of the download session.
     */
    total(): number {
        // Computes total
        return this.inits.reduce((total, init) => total + init.total, 0);
    }
}
