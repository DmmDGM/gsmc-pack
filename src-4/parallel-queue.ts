
type Job<Result> = () => Promise<Result>;

export default class ParallelQueue<Result> {
    private readonly hold: Job<Result>[] = [];
    private readonly pool: Set<Promise<Result>> = new Set();
    readonly parallel: number;

    constructor(parallel: number) {
        this.parallel = parallel;
    }

    available() {
        return this.pool.size < this.parallel;
    }

    holding() {
        return this.hold.length > 0;
    }

    async next(): Promise<void> {

    }

    queue(job: Job<Result>): void {
        this.hold.push(job);
        while(this.available() && this.holding()) {
            const next = this.hold.shift()!;
            this.pool.add(next());
        }
    }
}
