package environment

type Env struct {
	SERVER_PORT string
}

func Load() (Env, error) {
	envValues := &Env{}
	port, err := normalizeServerPort(envOrDefault("SERVER_PORT", ":8080"))
	if err != nil {
		return *envValues, err
	}

	envValues.SERVER_PORT = port

	return *envValues, nil
}
