# WhatsApp Delta Chat Bridge

Read and answer your WhatsApp messages in [Delta Chat](https://delta.chat). The bridge links to your WhatsApp account like WhatsApp Web does and passes messages on through a Delta Chat bot.

> [!WARNING]
> This project is a work in progress. Most of it has only been tested automatically, not yet with real accounts.
>
> It uses [whatsmeow](https://github.com/tulir/whatsmeow), an unofficial WhatsApp client library. WhatsApp may restrict or ban accounts that use unofficial clients.

## Features

- Each WhatsApp chat gets its own Delta Chat group. Reply in the group to answer in WhatsApp.
- Text, images, videos, audio and documents are forwarded in both directions. Stickers are forwarded from WhatsApp to Delta Chat.
- Only the Delta Chat addresses you allow can read and send messages.
- If a message can't be sent to WhatsApp, the bot replies with the reason.

## Setup

You need Docker with Docker Compose, WhatsApp on your phone and a Delta Chat profile.

1. Clone this repository and create a file named `.env` next to `compose.yml`. Enter the address of your Delta Chat profile:

   ```
   DC_ALLOWED_SENDERS=you@example.org
   ```

2. Build and start the bridge. The first build takes a while because it compiles the Delta Chat server.

   ```
   docker compose up -d --build
   docker compose logs -f
   ```

3. Link WhatsApp: on your phone, open **Linked devices** in WhatsApp and scan the QR code from the log. If the code expires, the bridge restarts and shows a new one.

4. Connect Delta Chat: after WhatsApp is linked, the log shows an invite link and a second QR code. Open the link or scan the code with Delta Chat.

WhatsApp messages that arrive before step 4 is finished are not forwarded, and they are not delivered later.

Treat the log as private. Anyone with the invite link can contact the bot, although it ignores everyone who isn't in `DC_ALLOWED_SENDERS`.

## Usage

**Reply:** write in the Delta Chat group of the WhatsApp chat. The bot creates the group when the first WhatsApp message arrives.

**Start a new chat:** send the bot a direct message with the phone number, including the country code, followed by the text:

```
+491234567890 Hello!
```

To send a file, attach it and start the caption with the number. A full WhatsApp address such as `491234567890@s.whatsapp.net` works as well.

**Mute instead of leaving:** the bot adds you to a group again if you leave it. It also removes everyone who isn't in `DC_ALLOWED_SENDERS`.

## Configuration

Set these variables in `.env`, then run `docker compose up -d` to apply them.

| Variable | Default | Description |
|---|---|---|
| `DC_ALLOWED_SENDERS` | empty | Comma-separated Delta Chat addresses that may read and send WhatsApp messages. If it is empty, nothing is forwarded. |
| `WHATSAPP_LOG_LEVEL` | `INFO` | Log level of the WhatsApp client: `DEBUG`, `INFO`, `WARN` or `ERROR` |

On the first start, the bot creates its Delta Chat account on `nine.testrun.org`. To use a different [chatmail relay](https://chatmail.at/relays), change the address at the end of the `Dockerfile` before the first start.

## Data

Everything is stored in `data/`, including the keys of your linked WhatsApp session and of the bot's Delta Chat account. Anyone with a copy can read and send your messages, so keep it private and include it in your backups.

To start over, stop the bridge, delete `data/` and remove the device under **Linked devices** in WhatsApp.

## Limitations

- Messages you send from your phone or another WhatsApp device are not shown in Delta Chat.
- Status updates and reactions are not forwarded. Other unsupported messages, such as locations and polls, are shown as a placeholder.
- WhatsApp files larger than 18 MiB are replaced by a placeholder.
- Later changes to names of WhatsApp chats are not applied to the Delta Chat groups, and group pictures are not copied.
- Edits and deletions are not carried over in either direction.

## Development

```
go vet ./...
go test ./...
go build .
```

A C compiler is required for SQLite. To run the bridge outside Docker, `deltachat-rpc-server` has to be in your `PATH`, and `/data` has to exist and be writable. Pass the relay as an argument, e.g. `dcaccount:nine.testrun.org`, and set `DC_ACCOUNTS_PATH`.

## License

[MIT](LICENSE)
