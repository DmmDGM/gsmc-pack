/** Defines a download init object. */
export default interface DownloadInit {
    /** The dirpath to the download file. */
    readonly dirpath: string;
    /** The filename of the download file. */
    readonly filename: string;
    /** The total download size of the download file. */
    readonly total: number;
    /** The download URL to the download file. */
    readonly url: string;
}
