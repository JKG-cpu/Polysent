package management

func UpdateSettings(targetRepository *string, targetRepositoryOwner *string, userAccount *string) error {
	if targetRepository != nil {
		settings.Repository = targetRepository
	}

	if targetRepositoryOwner != nil {
		settings.RepositoryOwner = targetRepositoryOwner
	}

	if userAccount != nil {
		settings.User = userAccount
	}

	return settings.Save()
}

func UpdateToken(token string) error {
	return tokenStore.Set(token)
}

func ClearToken() error {
	return tokenStore.Clear()
}
