package app

import "github.com/agneax/raagnix/internal/youtube"

func channelName(channel youtube.AccountChannel) string {
	if channel.Name != "" {
		return channel.Name
	}
	if channel.Handle != "" {
		return channel.Handle
	}
	return "that channel"
}
