# GSMC Pack

## Roadmap

- [x] `gsmc-pack init [--dry]`
- [ ] `gsmc-pack sync [--dry] [--parallel=SIZE]`
- [ ] `gsmc-pack add <..queries> [--body|--head] [--dry] [--parallel=SIZE]`
- [ ] `gsmc-pack update [..packages] [--body|--head] [--dry] [--parallel=SIZE]`
- [ ] `gsmc-pack test [..packages] [--verbose]`
- [ ] `gsmc-pack remove <..packages> [--body|--head] [--dry]`
- [ ] `gsmc-pack stat [--verbose]`
- [ ] `gsmc-pack list [--verbose]`
- [ ] `gsmc-pack info <..files> [--verbose]`
- [ ] `gsmc-pack file <..files> [--verbose]`
- [ ] `gsmc-pack search <..queries> [--verbose]`
- [ ] `gsmc-pack track <..files> [--dry]`
- [ ] `gsmc-pack trackall [--dry]`
- [ ] `gsmc-pack migrate <--loader=LOADER|--shader=SHADER|--version=VERSION> [--body|--head] [--dry] [--parallel=SIZE]`
- [ ] `gsmc-pack cache [--reset|--prune=DAYS]`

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
