# GSMC Pack

## Roadmap

- [x] `gsmc-pack init [--dry-run]`
- [ ] `gsmc-pack sync [--dry-run] [--parallel=SIZE]`
- [ ] `gsmc-pack add <..queries> [--file-only|--package-only] [--dry-run] [--parallel=SIZE]`
- [ ] `gsmc-pack update [..packages] [--file-only|--package-only] [--dry-run] [--parallel=SIZE]`
- [ ] `gsmc-pack test [..packages]`
- [ ] `gsmc-pack remove <..packages> [--file-only|--package-only] [--dry-run]`
- [ ] `gsmc-pack stat`
- [ ] `gsmc-pack list`
- [ ] `gsmc-pack info <..files>`
- [x] `gsmc-pack file <..files>`
- [x] `gsmc-pack search <..queries>`
- [ ] `gsmc-pack track <..files> [--dry-run]`
- [ ] `gsmc-pack trackall [--dry-run]`
- [ ] `gsmc-pack migrate <--loader=LOADER|--shader=SHADER|--version=VERSION> [--file-only|--package-only] [--dry-run] [--parallel=SIZE]`

## notepad

hai, dis me just writing som ides down so i can do som cool stuff later

- multi progress bar for stylezzzzzz

> https://github.com/vbauerster/mpb

- smth about golang's wait group so i can do cool parallelism

> like, waow, thats multiple things happening at once!

> okay i think how it works is that i have a main wait group that controls the parallel channels?

> and then each parallel has its own wait group so that it knows when to pull from the download queue

> when the download queue is empty, the parallel channels decrements the main wait group by 1

> and then we just wait for the main wait group to close to :3333

> maybe idk

- yuh? idk golang is a difficult language wtf

> but its pretty cool, way better than bun or rust slop

- hi here's some more notes for myself

> https://github.com/BurntSushi/toml

- gonna need this for parsing toml for parsing metadata

- ughhhhh ia htea myls felife

- why is everything so complicateddddddddddd

- my haed hurts

- hi thx for stpopping mbyy

- im actually so dead inside
