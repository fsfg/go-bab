package logger

import (
    "log"
    "os"
)

var info *log.Logger = log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
var Warn = log.New(os.Stdout, "WARNING: ", log.Ldate|log.Ltime|log.Lshortfile).Println
var Error = log.New(os.Stdout, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile).Println

func Info(v ...any) {
    info.Println(v...)
}
