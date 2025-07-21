package instructions

import (
	"fmt"
	"github.com/spf13/viper"
)

// Instruction represents a named transformation instruction
type Instruction struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// Instructions is a collection of instructions
type Instructions struct {
	Items             []Instruction
	ActiveInstruction string `mapstructure:"active_instruction" json:"active_instruction"`
}

func loadInstructions() (*Instructions, error) {

	if !viper.IsSet("instructions") {
		return &Instructions{}, nil
	}
	// Unmarshal the config into Instructions struct
	var instructions Instructions
	if err := viper.UnmarshalKey("instructions", &instructions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	return &instructions, nil
}

func List() (*Instructions, error) {
	instructions, err := loadInstructions()
	if err != nil {
		return nil, err
	}
	return instructions, nil
}

func Count() (int, error) {
	instructions, err := loadInstructions()
	if err != nil {
		return 0, err
	}
	return len(instructions.Items), nil
}

func Add(name, content string) error {
	instructions, err := loadInstructions()
	if err != nil {
		return err
	}
	instructions.Items = append(instructions.Items, Instruction{
		Name:    name,
		Content: content,
	})
	viper.Set("instructions", instructions)
	return viper.WriteConfig()
}

func SetActive(name string) error {
	instructions, err := loadInstructions()
	if err != nil {
		return err
	}
	for _, p := range instructions.Items {
		if p.Name == name {
			instructions.ActiveInstruction = name
			viper.Set("instructions", instructions)
			return viper.WriteConfig()
		}
	}
	return fmt.Errorf("instructions '%s' not found", name)
}

func Delete(name string) error {
	instructions, err := loadInstructions()
	if err != nil {
		return err
	}

	found := false
	var newItems []Instruction
	for _, p := range instructions.Items {
		if p.Name == name {
			found = true
			continue
		}
		newItems = append(newItems, p)
	}

	if !found {
		return fmt.Errorf("instruction '%s' not found", name)
	}

	instructions.Items = newItems
	viper.Set("instructions", instructions)
	return viper.WriteConfig()
}

func GetActive() (*Instruction, error) {
	instructions, err := loadInstructions()
	if err != nil {
		return nil, err
	}
	for _, p := range instructions.Items {
		if p.Name == instructions.ActiveInstruction {
			return &p, nil
		}
	}
	return nil, fmt.Errorf("active instruction '%s' not found", instructions.ActiveInstruction)
}
