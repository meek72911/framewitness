# FrameWitness

FrameWitness compares two short recordings of local system CPU, RAM and process activity. This repository contains source only. Build it below, then run as a standard user. No admin rights, network account or Python are required for the app. Linux x64 has been run and tested. Windows x64 has been cross-built but not run natively.

Keep the console open. Open the printed 127.0.0.1 link if the browser does not launch. Use -no-open for manual browser launch. Use a current Edge, Chrome or Firefox. Press Ctrl+C in the console to quit. Closing the tab alone leaves the foreground collector running. Recordings are held in memory until replaced or the program exits.

1. Check for LIVE · REAL DATA. Allow two seconds for process counters. No replay or simulated mode exists.
2. Record A during baseline activity. The default is 60 seconds. 10 and 30 seconds are also available.
3. Record B while repeating the activity with one change. Click Mark stutter when you notice one. The marker records elapsed receipt time at the collector, including browser latency. Cancel discards the draft and preserves the earlier completed run.
4. Compare averages, peaks and elapsed CPU curves. Export JSON before quitting. Only completed sessions are exported. No process data, host metadata or absolute timestamps go into the report. The live table can show sensitive process names, so check screenshots before sharing. Keep the local URL private.

## Measurement limits

The foreground process listens on a random IPv4 loopback port and samples every second. The page polls independently. CPU shows busy time over total time across processors, including kernel activity. Linux uses /proc/stat (idle plus iowait treated as idle), /proc/meminfo (total less available), and per-PID stat counters. Windows uses GetSystemTimes, GlobalMemoryStatusEx and Toolhelp with limited query access to GetProcessTimes. Multiple Windows processor groups disable CPU and process readings. GPU is unsupported. Protected, transient and unpaired processes can be absent. CPU share is relative to total system capacity. PIDs are live only. Process names and aggregate readings for each run stay in local memory and appear in the comparison. Check both tables before sharing a screenshot.

Means are arithmetic across available samples. Missing readings are null. Delays or suspend may produce fewer samples. Subsecond events can be missed. Markers are subjective, not frame-time measurements or proof of cause.

## Build from source (Go 1.25.5, Linux x64)
    go test -buildvcs=false -v -bench=. -benchtime=100x
    go build -buildvcs=false -trimpath -ldflags="-s -w" -o framewitness
    GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o FrameWitness.exe

Optional Linux browser test requires Python, psutil, Playwright and its Chromium browser. Run python browser_test.py from the extracted source with the Linux executable present. This intentionally starts three CPU workers for six seconds and writes FrameWitness.json and FrameWitness.png. Use an otherwise quiet machine. CHROMIUM may point to a local browser executable.

## Pass 2 comparison

After both runs finish, the process table groups all matched processes by executable name before averaging their combined CPU share over observed samples. The count n shows how often that group was measurable. Identical names can refer to unrelated programs. B only or A only means there were paired counter readings in just one recording. Absence does not establish that a program started or stopped. Ranking uses absolute change in mean CPU share or the observed mean for a group seen on one side only. Colored bars show magnitude, capped at 18 percentage points.

The amber flag shows the first CPU interval ending at or after the click. The count compares collected samples to the target of one per second. Delays over 1.5 seconds break the CPU line and receive amber shading. An interval spanning a gap is still a real average and is included in statistics. At a marker inside a gap the card warns instead of implying precise CPU timing. The JSON preserves actual elapsed sample times to make gaps independently checkable.

For a Linux-only gap check run python gap_test.py with the browser test requirements above. It pauses its own child collector for 2.3 seconds and resumes it. No such control exists in the application.

## Project and dependency notes

The monitor uses the Go standard library and its own embedded browser UI. Optional integration checks use Python and separately installed psutil, Playwright and Chromium. No software, binary, sample captures, monitor exports or screenshots are bundled here. No license grant is specified for the original project files.
