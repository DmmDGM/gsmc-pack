package download

import (
	"io"
	"net/http"
	"os"
)

type Download struct {
	Destpath string
	URL      string
}

// type Session []Download

// func NewSession([]string) (Session, chan Message) {

// }

// func (session Session) Download(channel chan Message, parallel int) {
// 	wait, index := new(sync.WaitGroup), new(int)
// 	for range parallel {
// 		go session.Spawn(channel, wait, index)
// 	}
// 	wait.Wait()
// }

// func (session Session) Spawn(channel chan Message, wait *sync.WaitGroup, index *int) {
// 	wait.Add(1)
// 	defer wait.Done()

// 	for *index < len(session) {
// 		current := *index
// 		*index++

// 		channel <- Message{
// 			Index:  current,
// 			Status: StartStatus,
// 		}

// 		err := session[current].Download()
// 		if err != nil {
// 			channel <- Message{
// 				Index:  current,
// 				Status: ErrorStatus,
// 				Error:  err,
// 			}
// 			continue
// 		}

// 		channel <- Message{
// 			Index:  current,
// 			Status: FinishStatus,
// 		}
// 	}
// }

func (download Download) Download() error {
	request, err := http.NewRequest("GET", download.URL, nil)
	if err != nil {
		return err
	}

	response, err := Client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	file, err := os.Create(download.Destpath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, response.Body)
	return err
}
