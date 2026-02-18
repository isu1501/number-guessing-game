# 🎮 Number Guessing Game (CLI – Go)

A simple CLI-based Number Guessing Game built in Go.

The computer randomly selects a number between 1 and 100, and the player must guess it within a limited number of attempts based on the selected difficulty level.

## 🚀 Features

- Random number generation between 1–100
- Three difficulty levels:
- Easy (10 attempts)
- Medium (5 attempts)
- Hard (3 attempts)
- Input validation
- Feedback after each guess (Too High / Too Low)
- Replay option
- Clean and modular Go implementation

## 🎯 How to Play

When the game starts:

1. A welcome message and rules are displayed.

2. Select a difficulty level:
```bash
1 → Easy   (10 chances)
2 → Medium (5 chances)
3 → Hard   (3 chances)
```

3. Enter your guess when prompted.

4. The game will respond:

    - 📉 Too low
    - 📈 Too high
    - 🎉 Correct guess

5. The game ends when:

    - You guess correctly
    - OR you run out of attempts

You’ll be asked whether you want to play again.

## 🔍 How It Works

- The random number is generated once per game session.
- The number remains constant until the game ends.

## 🌐 Project Page

Project Repository URL:

```bash 
https://roadmap.sh/projects/number-guessing-game
```

## 🧪 Future Improvements

- Add unit tests
- Add timer mode

