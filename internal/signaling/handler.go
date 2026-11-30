package signaling

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

func NewHandler(appCtx context.Context) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			log.Printf("ERROR: connection upgrade error %v\n", err.Error())
			return
		}
		defer conn.CloseNow()

		conn.SetReadLimit(1024)

		ctx, cancel := context.WithTimeout(appCtx, time.Duration(time.Minute*2))
		defer cancel()
		for {

			msgType, payload, err := conn.Read(ctx)
			if err != nil {
				log.Printf("ERROR: invalid payload %v\n", err.Error())
				return
			}
			switch msgType {
			case websocket.MessageText:
				childCtx, cancel := context.WithTimeout(ctx, time.Second*5)
				err = conn.Write(childCtx, websocket.MessageText, fmt.Appendf(nil, "Client sent: %v", string(payload)))
				cancel()
				if err != nil {
					log.Println("error : websocket write error:", err.Error())
					return

				}
			case websocket.MessageBinary:
				conn.Close(websocket.StatusUnsupportedData, "text messages only")
				return
			}
			// conn.Close(websocket.StatusNormalClosure, "")
		}

	}

}
