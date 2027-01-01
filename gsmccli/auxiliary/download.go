package auxiliary

import (
	"io"
	"net/http"
	"os"
	"path"
	"sync"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
)

type Queue []gsmclib.Package

func (queue Queue) Start(parallel int) {
	wg := new(sync.WaitGroup)
	index := new(int)
	wg.Add(parallel)

	for range parallel {
		go queue.Download(wg, index)
	}

	wg.Wait()
}

func (queue Queue) Download(wg *sync.WaitGroup, index *int) {
	defer wg.Done()

	for *index < len(queue) {
		i := *index
		*index++

		filename := path.Base(queue[i].Upstream.URL)
		res, _ := http.Get(queue[i].Upstream.URL)
		out, _ := os.Create(filename)

		defer out.Close()
		io.Copy(out, res.Body)
		// fmt.Println(res, err)
		// fmt.Println("hi", i)
	}
}
