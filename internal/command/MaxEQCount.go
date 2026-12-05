package command

// NewMaxEQCountCommand queries the number of custom EQ slots (cmd 0x44).
func NewMaxEQCountCommand() *Command {
	return NewCommand(0x44, []byte{})
}
