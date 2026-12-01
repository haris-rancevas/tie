# VHS types one byte at a time, so Bubble Tea reads a mouse sequence's ESC as
# the Escape key. This runs a command in a pty and forwards each escape
# sequence in one write.
import fcntl, os, select, sys, termios, tty

ESC = b"\x1b"
LONE_ESC_WAIT = 0.05


def read_sequence(fd):
    data = os.read(fd, 1)
    if data != ESC:
        return data
    while select.select([fd], [], [], LONE_ESC_WAIT)[0]:
        data += os.read(fd, 1)
        if len(data) > 2 and 0x40 <= data[-1] <= 0x7E:
            break
    return data


def main():
    pid, master = os.forkpty()
    if pid == 0:
        os.execvp(sys.argv[1], sys.argv[1:])
    fcntl.ioctl(master, termios.TIOCSWINSZ, fcntl.ioctl(0, termios.TIOCGWINSZ, b"\0" * 8))
    saved = termios.tcgetattr(0)
    tty.setraw(0)
    try:
        while True:
            ready = select.select([0, master], [], [])[0]
            if master in ready:
                try:
                    output = os.read(master, 65536)
                except OSError:
                    break
                if not output:
                    break
                os.write(1, output)
            if 0 in ready:
                os.write(master, read_sequence(0))
    finally:
        termios.tcsetattr(0, termios.TCSADRAIN, saved)
        os.waitpid(pid, 0)


main()
