# ListSerial

A command-line utility for listing available serial ports on your system.

## Features

- List all available serial ports
- Verbose mode for detailed information
- JSON output format
- Cross-platform support

## Installation

### From Source

```bash
git clone https://github.com/JoaoGSP/listserial.git
cd listserial
go build -o listserial
```

### Direct Install

```bash
go install github.com/JoaoGSP/listserial@latest
```

## Usage

### Basic Usage

```bash
./listserial
```

### Verbose Mode

```bash
./listserial -verbose
```

### JSON Output

```bash
./listserial -json
```

## Command Line Options

- `-verbose`: Display detailed information about the ports
- `-json`: Output results in JSON format

## Examples

### Standard Output

```
Portas seriais disponíveis:
 - /dev/ttyUSB0
 - /dev/ttyACM0
```

### JSON Output

```json
["/dev/ttyUSB0", "/dev/ttyACM0"]
```

## Dependencies

- [go.bug.st/serial](https://github.com/bugst/go-serial) - Serial port access library

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request
