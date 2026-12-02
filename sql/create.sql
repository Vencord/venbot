CREATE TABLE IF NOT EXISTS tickets (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    userId      TEXT    UNIQUE NOT NULL,
    channelId   TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS expressions (
    id          TEXT NOT NULL PRIMARY KEY,
    name        TEXT NOT NULL,
    formatType  TEXT NOT NULL CHECK(formatType IN ('png','apng','gif','lottie'))
);

CREATE TABLE IF NOT EXISTS expressionUses (
    id              TEXT    NOT NULL,
    expressionType  TEXT    NOT NULL CHECK(expressionType IN ('emoji','sticker')),
    usageType       TEXT    NOT NULL CHECK(usageType IN ('message','reaction')),
    userId          TEXT    NOT NULL,
    messageId       TEXT    NOT NULL,

    FOREIGN KEY (id) REFERENCES expressions (id)
);

CREATE INDEX IF NOT EXISTS expressionTypeIndex on expressionUses (expressionType);

CREATE INDEX IF NOT EXISTS expressionRankingIndex ON expressionUses (expressionType, usageType, id, userId);
CREATE INDEX IF NOT EXISTS memberExpressionIndex ON expressionUses (userId, expressionType, usageType, id);

CREATE TABLE IF NOT EXISTS stickyRoles (
    id      TEXT NOT NULL PRIMARY KEY,
    roleIds TEXT NOT NULL              -- Comma separated list of role IDs. Sqlite doesn't support arrays.
);

CREATE TABLE IF NOT EXISTS linkedGitHubs (
    githubId  TEXT NOT NULL PRIMARY KEY,
    discordId TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS discordIdIndex on linkedGitHubs (discordId);

CREATE TABLE IF NOT EXISTS userAvatarEmojis (
    userId      TEXT NOT NULL PRIMARY KEY,
    emojiId     TEXT NOT NULL,
    avatarHash  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS xp (
    userId  TEXT PRIMARY KEY NOT NULL,
    xp      INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS xpRankingIndex ON xp (xp DESC, userId);

CREATE TABLE IF NOT EXISTS autoResponses (
    name        TEXT NOT NULL PRIMARY KEY,
    match       TEXT NOT NULL,
    response    TEXT NOT NULL,
    contentTypes TEXT NOT NUll CHECK(contentTypes IN ('all','images','text')),
    channelIds  TEXT -- Comma separated list of channel IDs. Sqlite doesn't support arrays.
);
