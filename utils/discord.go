package utils

import (
	"bytes"
	"errors"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/diamondburned/arikawa/v3/utils/sendpart"
)

func Text(content string) api.SendMessageData {
	if UTF16Len(content) > 2000 {
		return File("response.txt", []byte(content))
	}

	return api.SendMessageData{Content: content}
}

func Attachment(name string, data []byte) sendpart.File {
	return sendpart.File{
		Name:   name,
		Reader: bytes.NewReader(data),
	}
}

func File(name string, data []byte) api.SendMessageData {
	return api.SendMessageData{
		Files: []sendpart.File{Attachment(name, data)},
	}
}

func Components(items ...discord.TopLevelComponent) api.SendMessageData {
	return api.SendMessageData{
		Flags:      discord.IsComponentsV2,
		Components: items,
	}
}

func Display(content string) *discord.TextDisplayComponent {
	return &discord.TextDisplayComponent{Content: content}
}

func Panel(top, bottom string) *discord.ContainerComponent {
	return &discord.ContainerComponent{
		Components: []discord.Component{
			Display(top),
			&discord.SeparatorComponent{
				Spacing: discord.SeparatorComponentSpacingSmallPadding,
				Divider: false,
			},
			Display(bottom),
		},
	}
}

func LargeSeparator(divider bool) *discord.SeparatorComponent {
	return &discord.SeparatorComponent{
		Spacing: discord.SeparatorComponentSpacingLargePadding,
		Divider: divider,
	}
}

func NoMentions() *api.AllowedMentions {
	return &api.AllowedMentions{Parse: []api.AllowedMentionType{}}
}

func IsNotFound(err error) bool {
	problem, ok := errors.AsType[*httputil.HTTPError](err)
	return ok && problem.Status == 404
}

func AvatarURL(target *discord.GuildUser, guild discord.GuildID) string {
	url := target.AvatarURL()
	if target.Member != nil && target.Member.Avatar != "" && guild.IsValid() {
		member := *target.Member
		member.User = target.User
		url = member.AvatarURL(guild)
	}
	return url
}
