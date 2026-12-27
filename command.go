package main 

func handleCommand(args []string , store * Store , w *bufio.Writer){
	name := string.toUpper(args[0])

	switch name{
	case "PING":
		// PING -->> PONG
		if len(args) == 1 {
			writeSimple(w, "PONG")
		} else if len(args) == 2 {
			writeBulk(w, args[1])
		} else {
			writeError(w, "ERR wrong number of arguments for 'ping' command")
		}
	case "SET":
		if len(args) == 3 {
			store.Set(args[1], args[2])
			writeSimple(w, "OK")
		} else {
			writeError(w, "ERR wrong number of arguments for 'set' command")
		}
	}
	case "GET":
		if len(args) == 2 {
			value, ok := store.Get(args[1])
			if ok {
				writeBulk(w, value)
			} else {
				writeNull(w)
			}
		} else {
			writeError(w, "ERR wrong number of arguments for 'get' command")
		}
	case "DEL":
		if len(args) == 2 {
			store.Del(args[1])
			writeSimple(w, "OK")
		} else {
			writeError(w, "ERR wrong number of arguments for 'del' command")
		}
	default:
		writeError(w, "ERR unknown command '"+name+"'")
	}
}