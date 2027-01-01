package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

var dcBot deltachat.Bot

func logEvent(bot *deltachat.Bot, accId uint32, event deltachat.EventType) {
	switch ev := event.(type) {
	case *deltachat.EventTypeInfo:
		log.Printf("INFO: %v", ev.Msg)
	case *deltachat.EventTypeWarning:
		log.Printf("WARNING: %v", ev.Msg)
	case *deltachat.EventTypeError:
		log.Printf("ERROR: %v", ev.Msg)
	}
}

// Configure the Delta Chat account if that has not happened yet.
func configureAccount(rpc *deltachat.Rpc, accId uint32) error {
	isConf, err := rpc.IsConfigured(accId)
	if err != nil {
		return fmt.Errorf("could not check Delta Chat configuration: %w", err)
	}
	if !isConf {
		log.Println("Bot not configured, configuring...")
		botFlag := "1"
		if err := rpc.SetConfig(accId, "bot", &botFlag); err != nil {
			return fmt.Errorf("could not configure Delta Chat: %w", err)
		}
		if err := rpc.AddTransportFromQr(accId, os.Args[1]); err != nil {
			return fmt.Errorf("could not configure Delta Chat: %w", err)
		}
	}
	return nil
}

// runBridgeBot processes Delta Chat events until ctx is cancelled.
func runBridgeBot(ctx context.Context, bot *deltachat.Bot, accId uint32) error {
	sysinfo, err := bot.Rpc.GetSystemInfo()
	if err != nil {
		return fmt.Errorf("could not get Delta Chat system info: %w", err)
	}
	log.Println("Running deltachat core", sysinfo["deltachat_core_version"])

	bot.On(&deltachat.EventTypeInfo{}, logEvent)
	bot.On(&deltachat.EventTypeWarning{}, logEvent)
	bot.On(&deltachat.EventTypeError{}, logEvent)
	allowedSenders := parseAllowedSenders(os.Getenv(allowedSendersEnv))
	if len(allowedSenders) == 0 {
		log.Printf("WARNING: %s is not set, no messages will be sent to WhatsApp", allowedSendersEnv)
	}
	bot.OnNewMsg(func(bot *deltachat.Bot, accId uint32, msgId uint32) {
		msg, err := bot.Rpc.GetMessage(accId, msgId)
		if err != nil {
			log.Printf("ERROR: could not load message %d: %v", msgId, err)
			return
		}
		if msg.FromId > deltachat.ContactLastSpecial {
			if !isAllowedSender(allowedSenders, msg) {
				log.Printf("WARNING: ignoring message from %s (encrypted: %t), not allowed by %s", msg.Sender.Address, msg.ShowPadlock, allowedSendersEnv)
				return
			}
			targetJid, body, err := parseOutgoing(msg.Text)
			if err != nil {
				log.Println(err)
				return
			}
			resp, err := waClient.SendMessage(
				context.Background(),
				targetJid,
				&waE2E.Message{
					Conversation: proto.String(body),
				},
			)
			log.Printf("resp=%+v err=%v", resp, err)
		}
	})

	inviteLink, err := bot.Rpc.GetChatSecurejoinQrCode(accId, nil)
	if err != nil {
		return fmt.Errorf("could not get Delta Chat invite link: %w", err)
	}
	log.Println("Listening at:", inviteLink)
	config := qrterminal.Config{
		Level:     qrterminal.M,
		Writer:    os.Stdout,
		BlackChar: qrterminal.BLACK,
		WhiteChar: qrterminal.WHITE,
		QuietZone: 1,
	}
	qrterminal.GenerateWithConfig(inviteLink, config)

	stopped := make(chan error, 1)
	go func() { stopped <- bot.Run() }()
	select {
	case <-ctx.Done():
		bot.Stop()
		return nil
	case err := <-stopped:
		if err != nil {
			return err
		}
		return errors.New("lost connection to the Delta Chat RPC server")
	}
}

// Get the first available account or create a new one if none exists.
func getAccount(rpc *deltachat.Rpc) (uint32, error) {
	accounts, err := rpc.GetAllAccountIds()
	if err != nil {
		return 0, fmt.Errorf("could not list Delta Chat accounts: %w", err)
	}
	if len(accounts) > 0 {
		return accounts[0], nil
	}
	accId, err := rpc.AddAccount()
	if err != nil {
		return 0, fmt.Errorf("could not create Delta Chat account: %w", err)
	}
	return accId, nil
}
