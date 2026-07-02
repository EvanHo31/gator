package main

import "fmt"

type command struct {
	name string
	args []string
}

type commands struct {
	handlers map[string]func(*state, command) error
}

func initCommmands() commands {
	c := commands{
		handlers: map[string]func(*state, command) error{},
	}
	return c
}

func (c *commands) run(s *state, cmd command) error {
	hdl, ok := c.handlers[cmd.name]
	if !ok {
		return fmt.Errorf("[%s] handler for not found", cmd.name)
	}
	if err := hdl(s, cmd); err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires a username!", cmd.name)
	}
	username := cmd.args[0]
	if err := s.cfg.SetUser(username); err != nil {
		return err
	}
	fmt.Println("set username to", s.cfg.Current_user_name)
	return nil
}
