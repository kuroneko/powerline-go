package main

import (
	"errors"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	pwl "github.com/justjanne/powerline-go/powerline"
)

const pythonVersionFileSuffix = "/.python-version"
const pythonGlobalVersionFileSuffix = "/version"

func runPyenvCommand(cmd string, args ...string) (string, error) {
	command := exec.Command(cmd, args...)
	out, err := command.Output()
	return string(out), err
}

// check PYENV_VERSION variable
func checkEnvForPyenvVersion() (string, error) {
	pyenvVersion := os.Getenv("PYENV_VERSION")
	if len(pyenvVersion) <= 0 {
		return "", errors.New("Not found in PYENV_VERSION")
	}
	return pyenvVersion, nil
}

// check existence of .python_version in tree until root path
func checkForPythonVersionFileInTree() (string, error) {
	var (
		workingDirectory string
		err              error
	)

	workingDirectory, err = os.Getwd()
	if err == nil {
		for workingDirectory != "/" {
			pythonVersion, pythonVersionErr := ioutil.ReadFile(workingDirectory + pythonVersionFileSuffix)
			if pythonVersionErr == nil {
				return strings.TrimSpace(string(pythonVersion)), nil
			}

			workingDirectory = filepath.Dir(workingDirectory)
		}
	}

	return "", errors.New("No .python_version file found in tree")
}

// check for global python version
func checkForGlobalPythonVersion() (string, error) {
	pyenvRootDir, found := os.LookupEnv("PYENV_ROOT")
	if !found {
		return "", errors.New("PYENV_ROOT not set.  no pyenv active?")
	}

	globalPythonVersion, err := ioutil.ReadFile(pyenvRootDir + pythonGlobalVersionFileSuffix)
	if err != nil {
		return "", errors.New("No global version file found in pyenv install")
	}
	return strings.TrimSpace(string(globalPythonVersion)), nil
}

// retrieve pyenv version output
func checkForPyenvOutput() (string, error) {
	// spawn pyenv and print out version
	out, err := runPyenvCommand("pyenv", "version")
	if err != nil {
		return "", errors.New("Not found in pyenv output")
	}
	items := strings.Split(out, " ")
	if len(items) <= 0 {
		return "", errors.New("Not found in pyenv output")
	}

	return items[0], nil
}

func segmentPyenv(p *powerline) []pwl.Segment {
	var (
		pyVer string
		err   error
	)

	pyVer, err = checkEnvForPyenvVersion()
	if err != nil {
		pyVer, err = checkForPythonVersionFileInTree()
	}
	if err != nil {
		pyVer, err = checkForGlobalPythonVersion()
	}
	if err != nil {
		pyVer, err = checkForPyenvOutput()
	}
	if err != nil {
		return []pwl.Segment{}
	}
	if pyVer == "system" {
		return []pwl.Segment{}
	}
	return []pwl.Segment{{
		Name:       "pyenv",
		Content:    p.symbols.VenvIndicator + " " + pyVer,
		Foreground: p.theme.TimeFg,
		Background: p.theme.TimeBg,
	}}
}
