package data

import "errors"

const APPNAME string = "Polysent"
const KEYFILENAME string = "key.bin"
const TOKENFILENAME string = "token.enc"
const SETTINGSFILENAME string = "settings.json"

var ErrNoToken = errors.New("no token set")
