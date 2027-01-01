package management

import "github.com/JKG-cpu/Polysent/internal/models"

func UpdateSettings(app *models.App, targetRepository *string, targetRepositoryOwner *string, userAccount *string) error {
	if targetRepository != nil {
		app.Settings.Repository = targetRepository
	}

	if targetRepositoryOwner != nil {
		app.Settings.RepositoryOwner = targetRepositoryOwner
	}

	if userAccount != nil {
		app.Settings.User = userAccount
	}

	return app.Settings.Save()
}

func UpdateToken(app *models.App, token string) error {
	return app.TokenStore.Set(token)
}

func ClearToken(app *models.App) error {
	return app.TokenStore.Clear()
}
