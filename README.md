# Pulse ⚡️

Pulse is a command-line interface (CLI) tool for tracing HTTP requests and visualizing the timing of each phase. It provides a detailed breakdown of network timings, including DNS lookup, TCP connection, TLS handshake, server processing, and content transfer, much like the network tab in browser developer tools.

## Demo
![Pulse Screenshot](assets/screenshot.png)

## Features

- **Detailed Timing Analysis**: Get granular insights into every step of an HTTP request.
- **Automatic Redirects**: Follows up to 10 HTTP redirects and shows the status and time of each one.
- **Waterfall Chart**: Shows when each phase started and how long it took, in color and sized to your terminal. Piped output is plain text.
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

The scheme is optional and defaults to `http://`.

### Example

```sh
pulse https://www.google.com
```

### Example Output

```
$ pulse https://www.google.com
https://www.google.com
200 OK · HTTP/2.0 · 17.8 KB · 92.8ms

DNS       ▆                                            2.1ms    2%
TCP        ▆▆▆▆▆▆▆                                    16.5ms   18%
TLS               ▆▆▆▆▆▆▆▆▆▆                          22.1ms   24%
Server                      ▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆     49.2ms   53%
Transfer                                         ▆     2.4ms    3%

Address   142.250.193.228:443
Resolved  142.250.193.228, 2404:6800:4001:804::2004
Security  TLS 1.3 · AES_128_GCM_SHA256
Speed     7.3 MB/s
```

Each bar starts when its phase began, so you can see where the time went. The slowest phase is bold.

Redirects are summarized in one line each, followed by the breakdown of the final response.

### Verbose output

Use `--verbose` (`-v`) for the full details of every request, redirects included:

```sh
pulse -v google.com
```

Below each chart, it adds:

- **Timing**: when each phase started and its exact duration
- **Connection**: local and remote addresses, whether the connection was reused, and every resolved IP
- **TLS**: version, cipher suite, ALPN protocol, and the certificate's subject, issuer, names and expiry
- **Response**: exact size, transfer speed, and all response headers

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
