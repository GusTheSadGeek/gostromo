package config

var passThroughDefaultConfig string = `
  

`

var defaultConfig string = `

vendor: 0x50d
product: 0x815

defaultDelay: 51
defaultDuration: 62
defaultLoopDelay: 43

ledRed: LED_NUML
ledGreen: LED_CAPSL
redBlue: LED_SCROLL

key_macros:
  "red":
    keys:
    - key: ShiftRed
      mod: ShiftRed

  "wheelF":
    keys:
    - key: ShiftF
      mod: ShiftF

  "wheelB":
    keys:
    - key: ShiftB
      mod: ShiftB

  "wheel":
    loop: False
    keys:
    - key: NoShift
      mod: NoShift
      delay: 3000
    - key: ReloadConfig
      mod: ReloadConfig

  "up":
    loop: True
    keys: 
    - key: KeyUp
  "down":
    loop: True
    keys: 
    - key: KeyDown
  "left":
    loop: True
    keys: 
    - key: KeyLeft
  "right":
    loop: True
    keys: 
    - key: KeyRight

  "01":
    loop: True
    keys:
    - key: A


  "02":
    loop: True
    keys:
    - key: B

  "03":
    loop: True
    keys:
    - key: C

  "04":
    loop: True
    keys:
    - key: D

  "05":
    keys:
    - key: "E"

  "06":
    keys:
    - key: "F"

  "07":
    keys:
    - key: "G"

  "08":
    keys:
    - key: "H"

  "09":
    keys:
    - key: "I"

  "10":
    keys:
    - key: "J"

  "11":
    keys:
    - key: "K"

  "12":
    keys:
    - key: "L"

  "13":
    keys:
    - key: "M"

  "14":
    keys:
    - key: "N"

  "thumb":  
    keys:
    - key: "space"

`
