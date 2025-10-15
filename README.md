# Pulse ⚡️

Pulse is a command-line interface (CLI) tool for tracing HTTP requests and visualizing the timing of each phase. It provides a detailed breakdown of network timings, including DNS lookup, TCP connection, TLS handshake, server processing, and content transfer, much like the network tab in browser developer tools.

## Demo
![Pulse Screenshot](assets/screenshot.png)

## Features

- **Detailed Timing Analysis**: Get granular insights into every step of an HTTP request.
- **Automatic Redirects**: Follows up to 10 HTTP redirects and provides a trace for each one.
- **Styled Output**: Uses `lipgloss` to present the information in a clean, readable, and colorful format in your terminal.
- **Connection Details**: Shows resolved IP addresses, remote address, and whether the connection was reused.
- **TLS Information**: Displays the TLS version and cipher suite used for the connection.

## Installation

### Using `go install`

If you have Go installed, you can install `pulse` directly:
```sh
go install github.com/ty-cs/pulse@latest
```

### From Source

Alternatively, you can clone the repository and build it from source.

```sh
git clone https://github.com/ty-cs/pulse.git
cd pulse
go build -o pulse .
```

## Usage

To trace a URL, simply pass it as an argument to the `pulse` command:

```sh
pulse [url]
```

### Example

```sh
pulse pulse https://www.google.com
```

### Example Output

```
  % pulse https://www.google.com
Trace for https://www.google.com
Timing Breakdown:
DNS Lookup           [                                        ] 2.10175ms
  Resolved IPs: [142.250.193.228 2404:6800:4001:804::2004]
TCP Connection       [#######                                 ] 16.48675ms
  Remote Addr: 142.250.193.228:443 (reused: false)
TLS Handshake        [#########                               ] 22.119292ms
  TLS Version: TLS 1.3, Cipher: TLS_AES_128_GCM_SHA256
Server Processing    [#####################                   ] 49.226ms
  HTTP Status: 200, Protocol: HTTP/2.0
Content Transfer     [#                                       ] 2.350417ms
  Content Size: 18266 bytes, Speed: 7589.25 KB/s

Total: 92.797583ms
```

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
