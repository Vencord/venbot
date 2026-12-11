# VenbotGo

Use Go 1.27. The module replaces Arikawa with a local checkout. To recreate it from a fresh clone of VenbotGo, run these commands from the module root.

```sh
git clone https://github.com/diamondburned/arikawa.git third_party/arikawa
git -C third_party/arikawa switch -c feat/port e170775edee61c3297870cafd2c406ee3f393daf
git -C third_party/arikawa apply ../../arikawa.patch
go build ./...
```

The patch adds installation and context fields, app permissions, authorizing owners and response edit flags. It preserves false separator dividers and fixes two unkeyed literals flagged by Go vet.
