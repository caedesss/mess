# mess
an open source macro for roblox

# cfg
boxing keybinds: A comma-separated list of keys or mouse buttons for your boxing moves (e.g., X2=U,C,V,G).

Direct bind: Typing C,V,G intercepts those keys, equips your claws, triggers the skill, and unequips the claws.

Remap syntax (Trigger=Target): Typing X2=U lets you press mouse button X2 to trigger the macro using the in-game keybind U.

Supported mouse buttons: MB / MMB / M3 (middle click), X1 / M4 (back side button), X2 / M5 (forward side button). Function keys F1–F9 are also supported.

Config File (mess.cfg)
Every change you make in the window is saved automatically to mess.cfg in the same directory as mess.exe. You can also edit this file directly with any text editor before launching the app:

# installation
to build install go from https://go.dev/dl/
and then open terminal in the same folder and paste these commands
```
go mod init mess
go build -ldflags="-H windowsgui" -o mess.exe .
```
