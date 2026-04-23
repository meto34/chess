package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// это - размер и цвет шахматных ячеек
const cellSize = 60

var selectedPiece string = ""

var (
	whiteCellColor = color.RGBA{232, 227, 215, 255} // Светло‑коричневый
	blackCellColor = color.RGBA{139, 90, 43, 255}   // Тёмно‑коричневый
)

func createCell(isBlack bool) *canvas.Rectangle {
	cell := canvas.NewRectangle(whiteCellColor)
	if isBlack {
		cell.FillColor = blackCellColor
	}
	cell.Resize(fyne.NewSize(cellSize, cellSize))
	return cell
}

func createChessBoard() fyne.CanvasObject {
	board := make([]fyne.CanvasObject, 0, 64)

	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			isBlack := (row+col)%2 == 1
			newCell := createCell(isBlack)
			board = append(board, newCell)
		}
	}

	// Создаём контейнер с сеткой 8×8
	return container.New(layout.NewGridLayout(8), board...)
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Шахматы")
	board := createChessBoard()
	card := widget.NewCard("", "", board)
	var btnRook, btnBishop, btnKnight *widget.Button
	btnRook = widget.NewButton("Добавить ладью", func() {
		selectedPiece = "rook"
		btnRook.Hide()
		btnBishop.Hide()
		btnKnight.Hide()
	})
	btnBishop = widget.NewButton("Добавить слона", func() {
		selectedPiece = "bishop"
		btnRook.Hide()
		btnBishop.Hide()
		btnKnight.Hide()
	})

	btnKnight = widget.NewButton("Добавить коня", func() {
		selectedPiece = "knight"
		btnRook.Hide()
		btnBishop.Hide()
		btnKnight.Hide()
	})

	// Группируем кнопки в горизонтальный контейнер
	buttonsContainer := container.NewHBox(
		btnRook,
		widget.NewLabel("  "), // отступ между кнопками
		btnBishop,
		widget.NewLabel("  "),
		btnKnight,
	)
	// Создаём фон
	background := canvas.NewRectangle(color.RGBA{230, 225, 210, 255})
	background.SetMinSize(fyne.NewSize(8*cellSize, 8*cellSize))

	content := container.NewBorder(
		nil, buttonsContainer, nil, nil,
		container.New(layout.NewStackLayout(), background, card),
	)

	finalContent := container.NewVBox(
		content,
	)
	myWindow.SetContent(finalContent)

	myWindow.ShowAndRun()
}
