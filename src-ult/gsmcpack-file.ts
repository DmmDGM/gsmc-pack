/**
 * The "gsmc-pack.json" file.
 */
export default class GSMCPackFile {
    static async resolve(filepath: string): Promise<GSMCPackFile> {
        const json = await Bun.file(filepath).json();
    }

    private constructor() {

    }
}


const hi = await GSMCPackFile.resolve("")