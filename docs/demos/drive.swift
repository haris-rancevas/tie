import AppKit
import CoreGraphics

let gridSize = (try? String(contentsOfFile: "/tmp/tie-demo/size", encoding: .utf8))?.split(separator: " ").compactMap { Double($0.trimmingCharacters(in: .whitespacesAndNewlines)) } ?? []
let rows = gridSize.first ?? 0
let columns = gridSize.last ?? 0
let bundleID = "com.superlogical.rex"
let typingDelay: useconds_t = 75_000
let blackDetect = "blackdetect=d=0.1:pix_th=0.05:pic_th=0.98"
let glideSteps = 24
let glideStepDelay: useconds_t = 16_000
let hoverEvery = 4
let clickPause: useconds_t = 350_000
let cellSize = CGSize(width: 7, height: 16)
let gridInset = CGVector(dx: 18, dy: 46)
let gifWidth = 1400
let captureMargin = 32.0
let windowRadius = 13.0
let gifFPS = 24
let conversionLimit = 120.0

let rex = "/tmp/tie-demo/bin/rexdemo"
let pointerShape = "\u{1b}]22;"
let cursors: [String: NSCursor] = ["": .iBeam, "default": .arrow, "pointer": .pointingHand, "ew-resize": .resizeLeftRight]

func fail(_ message: String) -> Never {
    FileHandle.standardError.write("drive: \(message)\n".data(using: .utf8)!)
    exit(1)
}

func run(_ arguments: [String], stdin: Pipe? = nil, stderr: Pipe? = nil) -> Process {
    let process = Process()
    process.executableURL = URL(fileURLWithPath: "/usr/bin/env")
    process.arguments = arguments
    process.standardInput = stdin
    process.standardError = stderr ?? FileHandle.nullDevice
    do { try process.run() } catch { fail("cannot run \(arguments[0])") }
    return process
}

func frontRexWindow() -> (pid: pid_t, number: Int, frame: CGRect) {
    guard let rex = NSRunningApplication.runningApplications(withBundleIdentifier: bundleID).first else { fail("open the Rex demo window first") }
    let windows = CGWindowListCopyWindowInfo([.optionOnScreenOnly], kCGNullWindowID) as? [[String: Any]] ?? []
    for window in windows where window[kCGWindowOwnerPID as String] as? pid_t == rex.processIdentifier && window[kCGWindowLayer as String] as? Int == 0 {
        if let bounds = window[kCGWindowBounds as String], let number = window[kCGWindowNumber as String] as? Int {
            return (rex.processIdentifier, number, CGRect(dictionaryRepresentation: bounds as! CFDictionary)!)
        }
    }
    fail("no Rex window on screen")
}

func setCursorsInBackground() {
    typealias Connection = @convention(c) () -> Int32
    typealias SetProperty = @convention(c) (Int32, Int32, CFString, CFTypeRef) -> Int32
    let symbols = dlopen(nil, RTLD_NOW)
    let connection = unsafeBitCast(dlsym(symbols, "_CGSDefaultConnection"), to: Connection.self)()
    _ = unsafeBitCast(dlsym(symbols, "CGSSetConnectionProperty"), to: SetProperty.self)(connection, connection, "SetsCursorInBackground" as CFString, kCFBooleanTrue)
}

func showBackdrop(around window: CGRect, below number: Int, for pid: pid_t) -> NSWindow {
    NSApplication.shared.setActivationPolicy(.accessory)
    setCursorsInBackground()
    let screenHeight = NSScreen.screens.first!.frame.height
    let area = window.insetBy(dx: -2 * captureMargin, dy: -2 * captureMargin)
    let backdrop = NSWindow(contentRect: NSRect(x: area.minX, y: screenHeight - area.maxY, width: area.width, height: area.height),
                            styleMask: .borderless, backing: .buffered, defer: false)
    backdrop.backgroundColor = .black
    backdrop.ignoresMouseEvents = true
    NSRunningApplication(processIdentifier: pid)?.activate()
    backdrop.order(.below, relativeTo: number)
    RunLoop.current.run(until: Date().addingTimeInterval(0.8))

    return backdrop
}

func block(_ name: String = "tie") -> String {
    (try? String(contentsOfFile: "/tmp/tie-demo/\(name)-block", encoding: .utf8))?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
}

struct Demo {
    let frame: CGRect
    var pointer = CGEvent(source: nil)!.location
    var tieOutput = (log: "", read: UInt64(0), shape: "")
    var keyboard = "tie"
    var reported = (x: -1, y: -1)
    var recorder: (process: Process, input: Pipe, movie: String)?

    var capture: CGRect { frame.insetBy(dx: -captureMargin, dy: -captureMargin) }

    func point(_ column: Double, _ row: Double) -> CGPoint {
        CGPoint(x: frame.minX + gridInset.dx + (column - 0.5) * cellSize.width, y: frame.minY + gridInset.dy + (row - 0.5) * cellSize.height)
    }

    func cell(_ at: CGPoint) -> (x: Int, y: Int) {
        (Int((at.x - frame.minX - gridInset.dx) / cellSize.width), Int((at.y - frame.minY - gridInset.dy) / cellSize.height))
    }

    func send(_ type: String, _ payload: String) {
        let session = (try? String(contentsOfFile: "/tmp/tie-demo/session", encoding: .utf8)) ?? ""
        let event = "{\"session_id\":\"\(session)\",\"block_id\":\"\(block())\",\"event\":{\"type\":\"\(type)\",\"payload\":{\(payload)}}}"
        run([rex, "api", "call", "block.event", event]).waitUntilExit()
    }

    func button(_ action: String, _ at: CGPoint, _ button: String = "left", mods: String = "") {
        let (x, y) = cell(at)
        send("mouse", "\"action\":\"\(action)\",\"button\":\"\(button)\",\"x\":\(x),\"y\":\(y),\"mods\":\"\(mods)\"")
    }

    func ensureFrontmost() {
        if NSWorkspace.shared.frontmostApplication?.bundleIdentifier != bundleID { fail("the demo window lost focus; stopped") }
    }

    mutating func followShape() {
        let log = "/tmp/tie-demo/tty-" + block().replacingOccurrences(of: "block:", with: "") + ".log"
        if log != tieOutput.log { tieOutput = (log, 0, "") }
        guard let file = FileHandle(forReadingAtPath: log) else { return }
        try? file.seek(toOffset: tieOutput.read)
        let text = String(decoding: file.readDataToEndOfFile(), as: UTF8.self)
        tieOutput.read = (try? file.offset()) ?? tieOutput.read
        if let start = text.range(of: pointerShape, options: .backwards) {
            tieOutput.shape = String(text[start.upperBound...].prefix { $0 != "\u{7}" && $0 != "\u{1b}" })
        }
        (cursors[tieOutput.shape] ?? .arrow).set()
    }

    mutating func movePointer(_ to: CGPoint, held: Bool = false, report: Bool = true) {
        CGEvent(mouseEventSource: nil, mouseType: .mouseMoved, mouseCursorPosition: to, mouseButton: .left)!.post(tap: .cghidEventTap)
        guard report, cell(to) != reported else { return }
        reported = cell(to)
        button("motion", to, held ? "left" : "none")
        followShape()
    }

    mutating func glide(_ column: Double, _ row: Double) {
        ensureFrontmost()
        let start = pointer, target = point(column, row)
        for step in 1...glideSteps {
            let t = Double(step) / Double(glideSteps), eased = t * t * (3 - 2 * t)
            movePointer(CGPoint(x: start.x + (target.x - start.x) * eased, y: start.y + (target.y - start.y) * eased),
                        report: step % hoverEvery == 0 || step == glideSteps)
            usleep(glideStepDelay)
        }
        pointer = target
    }

    mutating func click(_ column: Double, _ row: Double, right: Bool = false, mods: String = "") {
        glide(column, row)
        usleep(clickPause)
        button("press", pointer, right ? "right" : "left", mods: mods)
        usleep(60_000)
        button("release", pointer, right ? "right" : "left", mods: mods)
    }

    mutating func doubleClick(_ column: Double, _ row: Double) {
        glide(column, row)
        usleep(clickPause)
        for _ in 1...2 {
            button("press", pointer)
            usleep(40_000)
            button("release", pointer)
            usleep(80_000)
        }
    }

    mutating func drag(_ from: (Double, Double), to: (Double, Double)) {
        glide(from.0, from.1)
        usleep(clickPause)
        button("press", pointer)
        let start = pointer, target = point(to.0, to.1)
        for step in 1...glideSteps {
            let t = Double(step) / Double(glideSteps), eased = t * t * (3 - 2 * t)
            movePointer(CGPoint(x: start.x + (target.x - start.x) * eased, y: start.y + (target.y - start.y) * eased), held: true)
            usleep(glideStepDelay * 2)
        }
        pointer = target
        usleep(clickPause)
        button("release", pointer)
    }

    mutating func scroll(_ column: Double, _ row: Double, lines: Int32) {
        glide(column, row)
        let (x, y) = cell(pointer)
        for _ in 0..<abs(lines) {
            send("wheel", "\"x\":\(x),\"y\":\(y),\"delta_y\":\(lines < 0 ? -1 : 1)")
            usleep(60_000)
        }
    }

    func key(_ name: String) {
        let press = run([rex, "send-key", "-b", block(keyboard), name])
        press.waitUntilExit()
        if press.terminationStatus != 0 { fail("unknown key \(name)") }
        usleep(typingDelay)
    }

    var typeDelay = typingDelay

    func type(_ text: String) {
        for character in text {
            run([rex, "send", "-b", block(keyboard), String(character)]).waitUntilExit()
            usleep(typeDelay)
        }
    }

    var crop: String {
        mutating get {
        let scale = NSScreen.screens.first!.backingScaleFactor
        return "crop=\(Int(capture.width * scale)):\(Int(capture.height * scale)):\(Int(capture.minX * scale)):\(Int(capture.minY * scale))"
        }
    }

    mutating func shot(_ path: String) {
        run(["ffmpeg", "-y", "-f", "avfoundation", "-capture_cursor", "1", "-framerate", "30", "-i", "Capture screen 0:none",
             "-frames:v", "1", "-vf", crop, path]).waitUntilExit()
    }

    mutating func record() {
        let movie = NSTemporaryDirectory() + "tie-demo.mov"
        let input = Pipe()
        let process = run(["ffmpeg", "-y", "-f", "avfoundation", "-capture_cursor", "1", "-capture_mouse_clicks", "1",
                           "-framerate", "30", "-i", "Capture screen 0:none", "-vf", crop,
                           "-c:v", "libx264", "-preset", "ultrafast", "-crf", "16", movie], stdin: input)
        recorder = (process, input, movie)
        usleep(1_500_000)
    }

    func blackLeadIn(_ movie: String) -> String {
        let report = Pipe()
        let detect = run(["ffmpeg", "-i", movie, "-vf", blackDetect, "-an", "-f", "null", "-"], stderr: report)
        let text = String(decoding: report.fileHandleForReading.readDataToEndOfFile(), as: UTF8.self)
        detect.waitUntilExit()
        guard let found = text.range(of: #"black_start:0 black_end:[0-9.]+"#, options: .regularExpression) else { return "0" }
        return String(text[found].split(separator: ":").last!)
    }

    mutating func stop(output: String) {
        guard let recorder else { fail("stop without record") }
        recorder.input.fileHandleForWriting.write("q".data(using: .utf8)!)
        recorder.process.waitUntilExit()
        let height = Int((Double(gifWidth) * capture.height / capture.width / 2).rounded()) * 2
        let scale = Double(gifWidth) / capture.width
        let (m, w, h, r) = (Int(captureMargin * scale), Int(frame.width * scale), Int(frame.height * scale), Int(windowRadius * scale))
        let corner = { (at: String, near: Int, far: Int) in "pow(max(max(\(near + r)-\(at),\(at)-\(far - r)),0),2)" }
        let window = "if(lte(\(corner("X", m, m + w))+\(corner("Y", m, m + h)),\(r * r)),255,0)"
        let graph = NSTemporaryDirectory() + "tie-demo-filters.txt"
        try? """
            color=c=black:s=\(gifWidth)x\(height):d=1,format=gray,geq=lum='\(window)'[mask];
            [0:v]fps=\(gifFPS),scale=\(gifWidth):\(height):flags=lanczos,format=rgba[video];
            [video][mask]alphamerge,split[a][b];
            [a]palettegen=reserve_transparent=1:stats_mode=diff[p];
            [b][p]paletteuse=dither=none:diff_mode=rectangle:alpha_threshold=128
            """.write(toFile: graph, atomically: true, encoding: .utf8)
        let convert = run(["ffmpeg", "-y", "-ss", blackLeadIn(recorder.movie), "-i", recorder.movie, "-/filter_complex", graph, output])
        let deadline = Date().addingTimeInterval(conversionLimit)
        while convert.isRunning && Date() < deadline { usleep(200_000) }
        if convert.isRunning {
            convert.terminate()
            fail("making \(output) took over \(Int(conversionLimit))s; stopped it")
        }
        run(["gifsicle", "--batch", "-O3", output]).waitUntilExit()
        self.recorder = nil
    }
}

func numbers(_ words: [Substring]) -> [Double] {
    words.dropFirst().map { word in
        guard let number = Double(word) else { fail("bad number in \(words.joined(separator: " "))") }
        return number
    }
}

guard CommandLine.arguments.count == 2 else { fail("usage: drive.swift <demo file>") }
guard AXIsProcessTrusted() else { fail("grant Accessibility to your terminal so it can move the mouse") }
guard columns > 0, rows > 0 else { fail("start the demo tab with docs/demos/rex.sh first") }
guard let script = try? String(contentsOfFile: CommandLine.arguments[1], encoding: .utf8) else { fail("cannot read \(CommandLine.arguments[1])") }
let (pid, number, frame) = frontRexWindow()
let backdrop = showBackdrop(around: frame, below: number, for: pid)
var demo = Demo(frame: frame)
var output = ""
usleep(1_500_000)

for line in script.split(separator: "\n") where !line.trimmingCharacters(in: .whitespaces).isEmpty {
    let words = line.split(separator: " ")
    let rest = line.dropFirst(words[0].count + 1)
    let n = { numbers(words) }
    switch words[0] {
    case "output": output = String(rest)
    case "record": demo.record()
    case "stop": demo.stop(output: output)
    case "shot": demo.shot(String(rest))
    case "sleep": usleep(useconds_t(n()[0] * 1_000_000))
    case "type": demo.type(String(rest))
    case "focus": demo.keyboard = String(rest)
    case "typedelay": demo.typeDelay = useconds_t(n()[0] * 1_000_000)
    case "key": for _ in 0..<(words.count > 2 ? Int(words[2])! : 1) { demo.key(String(words[1])) }
    case "move": demo.glide(n()[0], n()[1])
    case "click": demo.click(n()[0], n()[1])
    case "rightclick": demo.click(n()[0], n()[1], right: true)
    case "doubleclick": demo.doubleClick(n()[0], n()[1])
    case "ctrlclick": demo.click(n()[0], n()[1], mods: "ctrl")
    case "drag": demo.drag((n()[0], n()[1]), to: (n()[2], n()[3]))
    case "sh": run(["/bin/bash", "-c", String(rest)]).waitUntilExit()
    case "scroll": demo.scroll(n()[0], n()[1], lines: Int32(n()[2]))
    case "scrollup": demo.scroll(n()[0], n()[1], lines: -Int32(n()[2]))
    default: fail("unknown step: \(line)")
    }
}

backdrop.close()
