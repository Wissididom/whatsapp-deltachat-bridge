package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	_ "github.com/mattn/go-sqlite3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, func() {
		log.Println("Shutting down...")
		stop() // A second signal ends the process immediately
	})
	// Errors caused by the shutdown itself are not failures
	if err := run(ctx); err != nil && ctx.Err() == nil {
		log.Fatalln("ERROR:", err)
	}
}

// run starts the bridge and blocks until ctx is cancelled or an error occurs.
func run(ctx context.Context) error {
	// Delta Chat has to be ready before WhatsApp connects, because
	// handleWhatsAppEvent forwards messages as soon as they arrive.
	trans := deltachat.NewIOTransport()
	if err := trans.Open(); err != nil {
		return fmt.Errorf("could not start the Delta Chat RPC server: %w", err)
	}
	defer trans.Close()
	// Only startup calls are cancelled on shutdown, so that messages being
	// forwarded at that moment can still be handed over.
	startupRpc := &deltachat.Rpc{Context: ctx, Transport: trans}
	bot := deltachat.NewBot(&deltachat.Rpc{Context: context.Background(), Transport: trans})
	accId, err := getAccount(startupRpc)
	if err != nil {
		return err
	}
	if err := configureAccount(startupRpc, accId); err != nil {
		return err
	}

	chats, err := openChatStore(ctx, "/data/bridge.db")
	if err != nil {
		return fmt.Errorf("could not open the bridge database: %w", err)
	}
	defer chats.Close()

	waLogLevel := parseLogLevel(os.Getenv(waLogLevelEnv))
	dbLog := waLog.Stdout("Database", waLogLevel, true)
	container, err := sqlstore.New(ctx, "sqlite3", "file:/data/whatsapp.db?_foreign_keys=on", dbLog)
	if err != nil {
		return fmt.Errorf("could not open the WhatsApp database: %w", err)
	}
	defer container.Close()
	// If you want multiple sessions, remember their JIDs and use .GetDevice(jid) or .GetAllDevices() instead.
	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		return fmt.Errorf("could not load the WhatsApp session: %w", err)
	}
	clientLog := waLog.Stdout("Client", waLogLevel, true)
	waClient := whatsmeow.NewClient(deviceStore, clientLog)
	b := &bridge{
		rpc:            bot.Rpc,
		accId:          accId,
		wa:             waClient,
		chats:          chats,
		allowedSenders: parseAllowedSenders(os.Getenv(allowedSendersEnv)),
	}
	waClient.AddEventHandler(b.handleWhatsAppEvent)
	defer waClient.Disconnect()
	if waClient.Store.ID == nil {
		// No ID stored, new login
		if err := pairWhatsApp(ctx, waClient); err != nil {
			return fmt.Errorf("WhatsApp pairing failed: %w", err)
		}
	} else {
		// Already logged in, just connect
		if err := waClient.Connect(); err != nil {
			return fmt.Errorf("could not connect to WhatsApp: %w", err)
		}
	}
	return b.run(ctx, bot)
}
