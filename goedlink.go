package main

import (
	"bufio"
	"flag"	// Terminal options like -input file
	"fmt"	// Printing text
	"io"
	"log"
	"os"
	"sort"
	"time"

	"github.com/EomerGames/goedlink/n8"
	"github.com/EomerGames/goedlink/nesrom"
)

var commands = map[string]func([]string) int{
	"appmode":		AppMode,
	"cp":			Copy,
	"info":			Info,
	"initfpga":		InitFpga,
	"getrtc":		GetRtc,
	"loadrom":		LoadRom,
	"mkdir":		MakeDirectory,
	"readmemory":	ReadMemory,
	"reboot":		Reboot,
	"recovery":		Recovery,
	"runrom":		RunRom,
	"servicemode":	ServiceMode,
	"setrtc":		SetRtc,
	"writeflash":	WriteFlash,
	"writememory":	WriteMemory,
}

/*	FlagOption
 * 	Used to pass which flags we need to SetupFlags()
*/
type FlagOption string
const (
	FlagSource		FlagOption = "source"
	FlagPath		FlagOption = "path"
	FlagAddress		FlagOption = "address"
	FlagLength		FlagOption = "length"
	FlagDestination FlagOption = "destination"
	FlagRomPath		FlagOption = "rom"
	FlagMapPath		FlagOption = "map"
	FlagTime		FlagOption = "time"
)

/*	CommandArgs
 *	Populated by arguments passed to SetupFlags().
*/
type CommandArgs struct {
	Device		*string
	Source		*string
	Destination *string
	Path		*string
	Address		*uint64
	Length		*int64
	UserTime	*string
	RomPath		*string
	MapPath		*string
	Usage func()
}

var versionNumber = "dev"

var N8 n8.N8

/*	SetupFlags
 *	Registers CLI data depending on calling function then parses. Cuts down on
 *	repetition in the command functions.
*/
func SetupFlags(name string, args []string, options ...FlagOption) *CommandArgs {
	flagSet := flag.NewFlagSet(name, flag.ExitOnError)

	result := &CommandArgs{
		Usage: flagSet.Usage,
	}

	flagSet.Bool("h", false, "show "+name+" command help")

	result.Device = flagSet.String("d", "/dev/ttyACM0", "Serial device path. Default: /dev/ttyACM0")
	for _, option := range options {
		switch option {
		case FlagSource:
			result.Source = flagSet.String("source", "", "Path to copy from, prefix with `sd:` for file on the SD card")
		case FlagPath:
			result.Path = flagSet.String("path", "", "(optional) Read data from a file (otherwise data is read from standard input)")
		case FlagAddress:
			result.Address = flagSet.Uint64("address", 0, "(required) Hex address to write to (eg. '0xa000', '40960', etc)")
		case FlagLength:
			result.Length = flagSet.Int64("length", 0, "(required) Number of bytes to read (eg. '0x40', '64', etc)")
		case FlagDestination:
			result.Destination = flagSet.String("destination", "", "Path to copy to, prefix with `sd:` for destination on the SD card")
		case FlagRomPath:
			result.RomPath = flagSet.String("rom", "", "Path to rom on computer")
		case FlagMapPath:
			result.MapPath = flagSet.String("map", "", "Path to copy from, prefix with `sd:` for file on the SD card")
		case FlagTime:
			result.UserTime = flagSet.String("time", time.Now().Format("2006-01-02 15:04:05"), "(optional) Time (format `YYYY-MM-DD HH:mm:SS`)")
		}
	}
	flagSet.Parse(args)
	return result
}


/*	AppMode
 *	Switches the N8 out of service mode.
*/
func AppMode(args []string) int {

	fs := SetupFlags("appmode", args)

	if *fs.Device == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	fmt.Println("[App Mode]")
	N8.ExitServiceMode()
	fmt.Println("[App Mode] ok")
	return 0

}

/*	Copy
 *	Copies a file on the N8. Prefix source/destination string with `sd:` to
 *	specify a location on the N8 SD card.
*/
func Copy(args []string) int {

	fs := SetupFlags("copy", args, FlagSource, FlagDestination)


	if *fs.Device == "" || *fs.Source == "" || *fs.Destination == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	N8.CopyFile(*fs.Source, *fs.Destination)
	fmt.Printf("[Copy] \"%s\" copied to \"%s\"\n", *fs.Source, *fs.Destination)

	return 0
}


/*	Info
 *	Prints the current configuration from the N8.
*/
func Info(args []string) int {

	fs := SetupFlags("info", args)

	if *fs.Device == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	N8.ExitServiceMode()
	config := N8.GetConfig()
	fmt.Println("[Info]")
	config.PrintFull()
	return 0
}


/*	InitFpga
 *	Initialises N8's FPGA. Reads FPGA init data from file and writes to FPGA.
*/
func InitFpga(args []string) int {

	fs := SetupFlags("initfpga", args, FlagPath, FlagLength)

	if *fs.Device == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	var buf []uint8

	if *fs.Path == "" {
		if *fs.Length == 0 {
			log.Fatalln("[fpgaInit] Length must be specified when reading from standard input")
		}
		buf = make([]uint8, *fs.Length)
		reader := bufio.NewReader(os.Stdin)
		for {
			_, err := reader.Read(buf)

			if err != nil {
				if err == io.EOF {
					break
				}
				fmt.Println("[writeMemory] Error reading input:", err)
				return 1
			}
		}
	} else {
		file, err := os.ReadFile(*fs.Path)
		if err != nil {
			log.Fatalf("[fpgaInit] Error reading file %s: %v", *fs.Path, err)
		}
		buf = make([]uint8, len(file))
		copy(buf, file)
	}

	N8.FpgaInit(buf, nil)
	return 0
}


/*	GetRtc
 *	Returns time currently set on the N8's real time clock.
*/
func GetRtc(args []string) int {

	fs := SetupFlags("getrtc", args)

	if *fs.Device == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	rtc := N8.GetRtc()
	rtc.Print()
	return 0
}

/*	LoadRom
 *	Loads ROM or OS.
 *	Auto-detects normal OM or `ROM_TYPE_OS`, optionally loads provided mapped
 *	data, and starts the ROM. Prints MapConfig.
*/
func LoadRom(args []string) int {

	fs := SetupFlags("loadrom", args, FlagRomPath, FlagMapPath)

	if *fs.Device == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	rom, err := nesrom.NewNesRom(*fs.RomPath)
	if err != nil {
		log.Fatalf("[loadRom] rom error: %v", err) // TODO: add a better error here
	}
	rom.Print()

	if rom.GetType() == nesrom.ROM_TYPE_OS {
		N8.LoadOS(rom, *fs.MapPath)
	} else {
		N8.LoadGame(*fs.RomPath, *fs.MapPath)
	}

	N8.GetConfig().Print()
	return 0
}

/*	MakeDirectory
 *	Creates a directory on the N8's SD card.
*/
func MakeDirectory(args []string) int {

	fs := SetupFlags("mkdir", args, FlagPath)

	if *fs.Device == "" || *fs.Path == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	N8.MakeDir(*fs.Path)
	fmt.Printf("[mkdir] \"%s\" created \n", *fs.Path)
	return 0
}

/*	ReadMemory
 *	Reads data from memory address on the NES.
 *	Writes data to file if a path is specified. Otherwise, prints to stdout.
*/
func ReadMemory(args []string) int {

	fs := SetupFlags("readmemory", args, FlagPath, FlagAddress, FlagLength)

	if *fs.Device == ""|| *fs.Address == 0 || *fs.Length == 0 {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	var buf []uint8 = make([]uint8, (uint32)(*fs.Length))
	N8.ReadMemory((uint32)(*fs.Address), buf, (uint32)(len(buf)))

	if *fs.Path == "" {
		fmt.Printf("[Read Memory]\n address $%04x-$%04x:\n", fs.Address, (uint32)(*fs.Address)+(uint32)(*fs.Length))

		for i, b := range buf {
			fmt.Printf(" %02x", b)
			if (i+1)%8 == 0 {
				fmt.Printf("  ")
			}
			if (i+1)%32 == 0 || i+1 == len(buf) {
				fmt.Printf("\n")
			}
		}
	} else {
		err := os.WriteFile(*fs.Path, buf, 0644)
		if err != nil {
			log.Fatalf("[readMemory] error writing to file %s: %v", *fs.Path, err)
		}
	}
	return 0
}

/*	Reboot
 *	Sends a reboot command to the N8.
 !	TODO: Doesn't work as expected on my N8 Pro.
*/
func Reboot(args []string) int {

	fs := SetupFlags("reboot", args)

	if *fs.Device == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	N8.Reboot()
	fmt.Println("[Reboot] N8 is rebooting")
	return 0
}

/*	Recovery
 *	Runs the N8 recovery operation.
*/
func Recovery(args []string) int {

	fs := SetupFlags("recovery", args)

	if *fs.Device == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	fmt.Println("[recovery] EDIO core recovery...")
	N8.Recovery()
	fmt.Println("[recovery] ok")
	return 0
}

/*	RunRom
 *	Runs a rom that already exists on the N8's SD card.
*/
func RunRom(args []string) int {

	fs := SetupFlags("run", args, FlagRomPath)

	if *fs.Device == "" || *fs.RomPath == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	N8.SelectGame(*fs.RomPath)
	N8.Command(n8.CMD_RUN_GAME)

	return 0
}

/*	ServiceMode
 *	Switches the N8 to Service Mode.
*/
func ServiceMode(args []string) int {
	fs := SetupFlags("servicemode", args)

	if *fs.Device == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	fmt.Println("[Service Mode]")
	N8.EnterServiceMode()
	fmt.Println("[Service Mode] ok")
	return 0
}

/*	SetRtc
 *	Sets the time on the N8's real time clock. Defaults to current time unless
 *	a time is specified.
*/
func SetRtc(args []string) int {

	fs := SetupFlags("setrtc", args, FlagTime)

	if *fs.Device == "" || *fs.UserTime == "" {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	t, err := time.Parse("2006-01-02 15:04:05", *fs.UserTime)
	if err != nil {
		log.Fatalf("[setrtc] error parsing time string %s: %v", *fs.UserTime, err)
	}
	N8.SetRtc(t)
	return 0
}

/*	GetProgramVersion
 *	Gets the current version number and prints it.
*/
func GetProgramVersion(args []string) int {

	fmt.Printf("Goedlink (EomerGames fork) version %s\n\n", versionNumber)
	return 0
}

/*	WriteFlash
 *	Writes data to the N8's flash. Reads data from file and writes to flash.
*/
func WriteFlash(args []string) int {
	fs := SetupFlags("writeflash", args, FlagPath, FlagAddress)

	if *fs.Device == "" || *fs.Path == "" || *fs.Address == 0 {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	file, err := os.ReadFile(*fs.Path)
	if err != nil {
		log.Fatalf("[writeMemory] error reading file %s: %v", *fs.Path, err)
	}

	N8.WriteFlash((uint32)(*fs.Address), file, (uint32)(len(file)))
	return 0
}

/*	WriteMemory
 *	Writes data to the N8's memory. Read data from file if a path is specified,
 *	otherwise reads from stdin.
*/
func WriteMemory(args []string) int {

	fs := SetupFlags("writememory", args, FlagPath, FlagAddress, FlagLength)

	if *fs.Device == "" || *fs.Address == 0 || *fs.Length == 0 {
		fs.Usage()
		return 1
	}

	N8.InitSerial(*fs.Device, time.Second*2)
	defer N8.Port.Close()

	var buf []uint8 = make([]uint8, *fs.Length)

	if *fs.Path == "" {
		reader := bufio.NewReader(os.Stdin)
		for {
			_, err := reader.Read(buf)

			if err != nil {
				if err == io.EOF {
					break
				}
				fmt.Println("[writeMemory] error reading input:", err)
				return 1
			}
		}
	} else {
		file, err := os.ReadFile(*fs.Path)
		if err != nil {
			log.Fatalf("[writeMemory] error reading file %s: %v", *fs.Path, err)
		}
		copy(buf, file)
	}
	N8.WriteMemory((uint32)(*fs.Address), buf, (uint32)(len(buf)))
	// TODO: some sort of output with details of the write operation.

	return 0
}

/*	Main
 *	Sanity check on number of arguments, drop helptext if needed, and
 *	ultimately call one of the command functions, passing the arguments to it
 *	for parsing.
*/
func main() {
	if len(os.Args) == 1 {
		helptext()
		os.Exit(1)
	}

	// Handle version aliases
	switch os.Args[1] {
	case "version", "-v", "--version":
		os.Exit(GetProgramVersion(nil))
	}

	cmd, ok := commands[os.Args[1]]
	if !ok {
		helptext()
		os.Exit(1)
	}

	os.Exit(cmd(os.Args[2:]))
}

/*	helptext
 *	Goes through the commands and prints their usage information.
*/
func helptext() int {

	GetProgramVersion(nil)

	keys := make([]string, 0, len(commands))
	for key := range commands {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	s := "Usage: goedlink [command] [options]\nAvailable commands:\n"
	for _, k := range keys {
		s += "  goedlink " + k + "\n"
	}
	s += "\nShow subcommand help:\n  goedlink [command] -h\n\n---\n"

	fmt.Println(s)

	return 0
}
