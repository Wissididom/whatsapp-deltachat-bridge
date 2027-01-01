package main

import (
	"context"
	"log"
	"os"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	_ "github.com/mattn/go-sqlite3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
)

func main() {
	// Delta Chat has to be ready before WhatsApp connects, because
	// waEventHandler forwards messages as soon as they arrive.
	trans := deltachat.NewIOTransport()
	if err := trans.Open(); err != nil {
		log.Fatalln(err)
	}
	defer trans.Close()
	rpc := &deltachat.Rpc{Context: context.Background(), Transport: trans}
	dcBot = *deltachat.NewBot(rpc)
	accId, err := getAccount(rpc)
	if err != nil {
		log.Fatalln(err)
	}
	configureAccount(&dcBot, accId)

	waLogLevel := parseLogLevel(os.Getenv(waLogLevelEnv))
	dbLog := waLog.Stdout("Database", waLogLevel, true)
	ctx := context.Background()
	container, err := sqlstore.New(ctx, "sqlite3", "file:/data/whatsapp.db?_foreign_keys=on", dbLog)
	if err != nil {
		panic(err)
	}
	// If you want multiple sessions, remember their JIDs and use .GetDevice(jid) or .GetAllDevices() instead.
	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		panic(err)
	}
	clientLog := waLog.Stdout("Client", waLogLevel, true)
	waClient = whatsmeow.NewClient(deviceStore, clientLog)
	waClient.AddEventHandler(waEventHandler)
	if waClient.Store.ID == nil {
		// No ID stored, new login
		if err := pairWhatsApp(ctx, waClient); err != nil {
			waClient.Disconnect()
			trans.Close()
			log.Fatalln("WhatsApp pairing failed:", err)
		}
	} else {
		// Already logged in, just connect
		err = waClient.Connect()
		if err != nil {
			panic(err)
		}
	}
	defer waClient.Disconnect()
	runBridgeBot(&dcBot, accId)
}
