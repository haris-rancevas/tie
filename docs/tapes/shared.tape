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
Env XDG_CONFIG_HOME "/tmp/tie-demo-config"
Env TERM_PROGRAM "vhs"

Hide
Type `rm -rf /tmp/tie-demo-config /tmp/demo && R=$PWD && tie() { python3 -I "$R/docs/tapes/pty.py" "$R/tie" "$@"; } && export PS1='$ ' && git clone -q . /tmp/demo/tie && cd /tmp/demo/tie && clear` Enter
Sleep 1.5s
Show
