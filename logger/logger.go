package logger

import (
	"log"
	"os"
)

const accessCodeToOpenFile os.FileMode = 0644

var (
	infoLogger *log.Logger
	errorLogger  *log.Logger
	systemLogger *log.Logger
	logFile *os.File
)

func InitLogger(fileName string) {
	infoLogger, errorLogger, systemLogger = createLoggers(fileName)
}

func openFile(fileName string) (*os.File, error) {
	file, err := os.OpenFile(fileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, accessCodeToOpenFile)
	return file, err
}

func createLoggers(fileName string) (*log.Logger, *log.Logger, *log.Logger) {
	file, err := openFile(fileName)
	if err != nil {
		log.Printf("ВНИМАНИЕ: не удалось открыть файл логов %s: %v. Пишем логи в консоль\n", fileName, err)
		file = os.Stdout
	} else {
		logFile = file
	}

	infoLogger := log.New(file, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLogger := log.New(file, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
	systemLogger := log.New(file, "SYSTEM: ", log.Ldate|log.Ltime|log.Lshortfile)

	return infoLogger, errorLogger, systemLogger
}

func Info(msg string) {
	infoLogger.Output(2, msg)
}

func Error(msg string) {
	errorLogger.Output(2, msg)
}

func System(msg string) {
	systemLogger.Output(2, msg)
}

func CloseFile() {
	if logFile != nil {
		logFile.Close()
	}
}