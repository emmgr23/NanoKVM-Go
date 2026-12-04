package router

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"NanoKVM-Server/service/rigel"
	"NanoKVM-Server/utils"
)

// Webcam (F9, 04/12) : la page envoie des images JPEG par WebSocket, une
// par message ; rigel.Webcam les donne au pilote UVC. Même contrôle
// d'origine que les autres WebSocket du serveur.
var upgraderWebcam = websocket.Upgrader{
	ReadBufferSize:  64 << 10,
	WriteBufferSize: 1 << 10,
	CheckOrigin:     utils.CheckWebSocketOrigin,
}

// Une image 1280x720 en JPEG fait 100 à 300 Ko ; 2 Mo arrête un envoi fou.
const imageWebcamMax = 2 << 20

func brancherWebcam(api gin.IRoutes) *rigel.Webcam {
	w := &rigel.Webcam{RedemarrerUSB: redemarrerUSB}
	w.Routes(api)
	api.GET("/webcam/ws", func(c *gin.Context) {
		conn, err := upgraderWebcam.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetReadLimit(imageWebcamMax)
		for {
			t, b, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if t == websocket.BinaryMessage {
				w.Image(b)
			}
		}
	})
	go w.Servir(context.Background())
	return w
}
