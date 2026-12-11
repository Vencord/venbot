package bot

import (
	"sync"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/session"
)

// Prefix messages carry role IDs but no resolved permissions.
type guildManagers struct {
	mu     sync.RWMutex
	guilds map[discord.GuildID]managers
}

type managers struct {
	owner discord.UserID
	roles map[discord.RoleID]bool
}

func managesMessages(p discord.Permissions) bool {
	return p.Has(discord.PermissionManageMessages) || p.Has(discord.PermissionAdministrator)
}

func (m *guildManagers) track(s *session.Session) {
	s.AddSyncHandler(func(*gateway.ReadyEvent) {
		m.mu.Lock()
		defer m.mu.Unlock()

		m.guilds = make(map[discord.GuildID]managers)
	})

	s.AddSyncHandler(func(e *gateway.GuildCreateEvent) {
		m.update(e.Guild)
	})

	s.AddSyncHandler(func(e *gateway.GuildUpdateEvent) {
		m.update(e.Guild)
	})

	s.AddSyncHandler(func(e *gateway.GuildDeleteEvent) {
		m.mu.Lock()
		defer m.mu.Unlock()

		delete(m.guilds, e.ID)
	})

	s.AddSyncHandler(func(e *gateway.GuildRoleCreateEvent) {
		m.updateRole(e.GuildID, e.Role)
	})

	s.AddSyncHandler(func(e *gateway.GuildRoleUpdateEvent) {
		m.updateRole(e.GuildID, e.Role)
	})

	s.AddSyncHandler(func(e *gateway.GuildRoleDeleteEvent) {
		m.updateRole(e.GuildID, discord.Role{ID: e.RoleID})
	})
}

func (m *guildManagers) update(guild discord.Guild) {
	roles := make(map[discord.RoleID]bool)
	for _, role := range guild.Roles {
		if managesMessages(role.Permissions) {
			roles[role.ID] = true
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.guilds[guild.ID] = managers{owner: guild.OwnerID, roles: roles}
}

func (m *guildManagers) updateRole(id discord.GuildID, role discord.Role) {
	m.mu.Lock()
	defer m.mu.Unlock()

	roles := m.guilds[id].roles
	if roles == nil {
		return
	}

	if managesMessages(role.Permissions) {
		roles[role.ID] = true
	} else {
		delete(roles, role.ID)
	}
}

func (m *guildManagers) canManage(id discord.GuildID, user discord.UserID, member *discord.Member) bool {
	if !id.IsValid() {
		return false
	}
	if member != nil && member.Permissions != nil {
		return managesMessages(*member.Permissions)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	guild := m.guilds[id]
	if guild.owner == user || guild.roles[discord.RoleID(id)] {
		return true
	}

	if member != nil {
		for _, role := range member.RoleIDs {
			if guild.roles[role] {
				return true
			}
		}
	}

	return false
}
