package utils

import (
	"bufio"
	"fmt"
	"gomake/types"
	"os"
	"os/exec"
	"strings"
)

func ReadFirstLine(filePath string) (string, error) {
	file, err := os.Open(filePath)

	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	if scanner.Scan() {
		line := scanner.Text()
		return line, nil
	}

	if err := scanner.Err(); err != nil {
		return "", nil
	}

	return "", fmt.Errorf("filepath is empty")
}

func ParseFile(filePath string) (map[string]types.Target, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	targets := make(map[string]types.Target)
	var currentTarget *types.Target

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			name := strings.TrimSpace(parts[0])
			prereq := strings.Fields(strings.TrimSpace(parts[1]))

			currentTarget = &types.Target{
				Name:          name,
				Prerequisites: prereq,
			}

			targets[name] = *currentTarget
		} else if currentTarget != nil {
			currentTarget.Commands = append(currentTarget.Commands, types.Command{Line: line})
			targets[currentTarget.Name] = *currentTarget
		}
	}

	return targets, scanner.Err()
}

func ExecuteTarget(target types.Target) error {
	for _, command := range target.Commands {
		cmd := exec.Command("sh", "-c", command.Line)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return err
		}
	}
	return nil
}

func NeedsRebuilding(target types.Target) (bool, error) {
	if len(target.Prerequisites) == 0 {
		return true, nil
	}

	fileInfo, err := os.Stat(target.Name)

	if os.IsNotExist(err) {
		return true, nil
	} else if err != nil {
		return false, err
	}

	modTime := fileInfo.ModTime()

	for _, prereq := range target.Prerequisites {
		prereqInfo, err := os.Stat(prereq)

		if err != nil {
			return false, err
		}

		if prereqInfo.ModTime().After(modTime) {
			return true, nil
		}

	}

	return false, nil
}
