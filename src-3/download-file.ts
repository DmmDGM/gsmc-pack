// export default interface DownloadData {
//     readonly dirpath: string;
//     readonly filepath: string;
//     readonly filename: string;
//     readonly total: number;
//     readonly url: string;
//     hash(): Promise<string>;
//     size(): Promise<number>;
// }
export default class DownloadFile {
    readonly dirpath: string;
    readonly filepath: string;
    readonly filename: string;
    readonly total: number;
    readonly url: string;
}