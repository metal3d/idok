package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/metal3d/idok/asserver"
	"github.com/metal3d/idok/tunnel"
	"github.com/metal3d/idok/utils"
)

// Current VERSION - should be var and not const to be
// set at compile time (see Makefile OPTS)
var (
	VERSION = "notversionned"
)

func main() {

	// flags
	var (
		xbmcaddr     = flag.String("target", "", "xbmc/kodi ip (raspbmc address, ip or hostname)")
		username     = flag.String("login", "", "jsonrpc login (configured in xbmc settings)")
		password     = flag.String("password", "", "jsonrpc password (configured in xbmc settings)")
		viassh       = flag.Bool("ssh", false, "use SSH Tunnelling (need ssh user and password)")
		nossh        = flag.Bool("nossh", false, "force to not use SSH tunnel - usefull to override configuration file")
		port         = flag.Int("port", 8080, "local port (ignored if you use ssh option)")
		sshuser      = flag.String("sshuser", "pi", "ssh login")
		sshpassword  = flag.String("sshpass", "", "ssh password")
		sshport      = flag.Int("sshport", 22, "target ssh port")
		version      = flag.Bool("version", false, fmt.Sprintf("Print the current version (%s)", VERSION))
		xbmcport     = flag.Int("targetport", 8080, "XBMC/Kodi jsonrpc port")
		stdin        = flag.Bool("stdin", false, "read file from stdin to stream")
		queue        = flag.Bool("queue", false, "add media to a Kodi playlist instead of playing it immediately (URL/YouTube only)")
		playlist     = flag.Int("playlist", 1, "Kodi playlist id used with -queue (0=music, 1=video, 2=pictures)")
		confexample  = flag.Bool("conf-example", false, "print a configuration file example to STDOUT")
		disablecheck = flag.Bool("disable-check-release", false, "disable release check")
		checknew     = flag.Bool("check-release", false, "check for new release")
	)

	flag.Usage = utils.Usage

	flag.Parse()

	// print the current version
	if *version {
		fmt.Println(VERSION)
		fmt.Println("Compiled for", runtime.GOOS, runtime.GOARCH)
		os.Exit(0)
	}

	// If user asks to prints configuration file example, print it and exit
	if *confexample {
		utils.PrintExampleConfig()
		os.Exit(0)
	}

	// Set new configuration from options
	conf := &utils.Config{
		Target:       *xbmcaddr,
		Targetport:   *xbmcport,
		Localport:    *port,
		User:         *username,
		Password:     *password,
		Sshuser:      *sshuser,
		Sshpassword:  *sshpassword,
		Sshport:      *sshport,
		Ssh:          *viassh,
		ReleaseCheck: !*disablecheck,
	}

	// check if conf file exists and override default options
	if filename, found := utils.CheckLocalConfigFiles(); found {
		if err := utils.LoadLocalConfig(filename, conf); err != nil {
			log.Fatal(err)
		}
	}

	// options given on the command line override the configuration file
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "target":
			conf.Target = *xbmcaddr
		case "targetport":
			conf.Targetport = *xbmcport
		case "port":
			conf.Localport = *port
		case "login":
			conf.User = *username
		case "password":
			conf.Password = *password
		case "sshuser":
			conf.Sshuser = *sshuser
		case "sshpass":
			conf.Sshpassword = *sshpassword
		case "sshport":
			conf.Sshport = *sshport
		case "ssh":
			conf.Ssh = *viassh
		case "disable-check-release":
			conf.ReleaseCheck = !*disablecheck
		}
	})

	// Release check
	if *checknew || conf.ReleaseCheck {
		p := filepath.Join(os.TempDir(), "idok_release_checked")
		stat, err := os.Stat(p)
		isold := false

		// if file exists and is old, we must recheck
		if err == nil && time.Since(stat.ModTime()) > 24*time.Hour {
			isold = true
		}

		// if doesn't exists, or is old, or we have -check-release flag, do check
		if os.IsNotExist(err) || isold || *checknew {
			release, err := utils.CheckRelease()
			if err != nil {
				log.Println(err)
			} else if release.TagName != VERSION {
				log.Println("A new release is available on github: ", release.TagName)
				log.Println("You can download it from ", release.Url)
			}
		}
		// create the file
		if f, err := os.Create(p); err != nil {
			log.Println(err)
		} else {
			f.Close()
		}

		// quit if -check-release flag
		if *checknew {
			os.Exit(0)
		}
	}

	if conf.Target == "" {
		fmt.Println("\033[33mYou must provide the xbmc server address\033[0m")
		flag.Usage()
		os.Exit(1)
	}

	utils.SetTarget(conf)

	if *queue {
		if *playlist < 0 || *playlist > 2 {
			fmt.Println("\033[33mPlaylist id must be between 0 and 2\033[0m")
			os.Exit(1)
		}
		if *stdin {
			fmt.Println("\033[33mQueueing stdin is not supported\033[0m")
			os.Exit(1)
		}
		if len(flag.Args()) < 1 {
			fmt.Println("\033[33mYou must provide a media URL to queue\033[0m")
			flag.Usage()
			os.Exit(2)
		}

		arg := flag.Arg(0)
		if youtube, vid := utils.IsYoutubeURL(arg); youtube {
			if err := utils.QueueMedia(utils.YoutubePluginURL(vid), *playlist); err != nil {
				log.Fatal(err)
			}
			os.Exit(0)
		}

		if ok, _ := utils.IsOtherScheme(arg); ok {
			if err := utils.QueueMedia(arg, *playlist); err != nil {
				log.Fatal(err)
			}
			os.Exit(0)
		}

		fmt.Println("\033[33mQueueing is only supported for remote URLs and YouTube links\033[0m")
		os.Exit(1)
	}

	var dir, file string

	// we don't use stdin, so we should check if scheme is file, youtube or other...
	if !*stdin {
		if len(flag.Args()) < 1 {
			fmt.Println("\033[33mYou must provide a file to serve\033[0m")
			flag.Usage()
			os.Exit(2)
		}

		if youtube, vid := utils.IsYoutubeURL(flag.Arg(0)); youtube {
			log.Println("Youtube video, using youtube addon from XBMC/Kodi")
			<-utils.PlayYoutube(vid)
			os.Exit(0)
		}

		if ok, local := utils.IsOtherScheme(flag.Arg(0)); ok {
			log.Println("\033[33mWarning, other scheme could be not supported by you Kodi/XBMC installation. If doesn't work, check addons and stream\033[0m")
			<-utils.SendBasicStream(flag.Arg(0), local)
			os.Exit(0)
		}

		// find the good path
		toserve := flag.Arg(0)
		dir = "."
		toserve, _ = filepath.Abs(toserve)
		file = filepath.Base(toserve)
		dir = filepath.Dir(toserve)

	}

	if conf.Ssh && !*nossh {
		config := tunnel.NewConfig(conf.Sshuser, conf.Sshpassword)
		// serve ssh tunnel !
		if !*stdin {
			tunnel.SshHTTPForward(config, file, dir)
		} else {
			tunnel.SshForwardStdin(config)
		}
	} else {
		// serve local port !
		if !*stdin {
			asserver.HttpServe(file, dir, conf.Localport)
		} else {
			asserver.TCPServeStdin(conf.Localport)
		}
	}
}
