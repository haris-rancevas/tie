Set Shell "bash"
Set FontFamily "JetBrainsMono Nerd Font"
Set FontSize 15
Set Width 1400
Set Height 840
Set Padding 14
Set Framerate 24
Set TypingSpeed 75ms
Set Theme "Builtin Dark"
Set WindowBar Colorful
Set BorderRadius 10
Set Margin 24
Set MarginFill "#16161e"
Env XDG_CONFIG_HOME "/tmp/ide-demo-config"

Hide
Type "rm -rf /tmp/ide-demo-config && cd examples/bun-api && bun install --silent && clear && ../../ide ." Enter
Sleep 2.5s
Show
