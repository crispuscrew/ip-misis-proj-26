// Пакет stockpile - физический симулятор укладки и отбора (stack-and-reclaim).
//
// Реальный усреднительный склад - длинный и тонкий штабель: его длина намного
// больше ширины и высоты. Материал укладывается тонкими СЛОЯМИ (укладка) и
// позже вырезается отбором. Если рез идёт поперёк направления, вдоль которого
// штабель набирался во времени, один срез смешивает рейсы, разнесённые по всему
// времени формирования штабеля, - это смешение и есть усреднение.
//
// Штабель моделируется как продольный разрез: сетка ячеек по позиции вдоль
// длины и по слою (глубине в сечении). Укладка (Stack) наполняет ячейки
// временным потоком рейсов в порядке, заданном стратегией; отбор (Reclaim)
// собирает ячейки в выходные срезы в заданном направлении. Усреднение зависит
// от согласования направлений укладки и отбора.
package stockpile

import "github.com/user/stockpile-sim/internal/generator"

// Ключи стратегий укладки.
const (
	ConePly = "cone-ply" // конусная: набираем высоту, потом продвигаемся вдоль длины
	Chevron = "chevron"  // шеврон: слои во всю длину, змейкой
)

// Ключи направления отбора.
const (
	ReclaimAcross = "across" // рез поперёк слоёв (вертикальный столбец) - полный торец
	ReclaimPeel   = "peel"   // снятие слой за слоем (горизонтальный ряд)
)

// Slot - одна небольшая порция уложенной руды (ячейка укладки) со смешанным
// содержанием и массой.
type Slot struct {
	Grade  float64
	Weight float64
}

// Pile - уложенный штабель, хранится как сетка [позиция][слой] из ячеек.
// NPos позиций идут вдоль длины; NLayers ячеек стоят слоями в каждом сечении
// (вертикальное направление укладки).
type Pile struct {
	NPos    int
	NLayers int
	Slots   [][]Slot // [позиция][слой]
	Method  string
}

// Slice - один отобранный поперечный срез: смешанное содержание и масса,
// которые фабрика получает за один шаг продвижения заборщика вдоль длины.
type Slice struct {
	Pos    int
	Grade  float64
	Weight float64
}

type cellRef struct{ pos, layer int }

// Stack строит штабель из временного потока выбранной стратегией. nPos - число
// позиций вдоль длины (шагов отбора); nLayers - число слоёв в каждом сечении.
// Каждая ячейка вмещает одинаковую номинальную массу, поэтому поток равномерно
// распределяется по ячейкам в порядке наполнения.
func Stack(feed []generator.Trip, nPos, nLayers int, method string) Pile {
	p := Pile{
		NPos:    nPos,
		NLayers: nLayers,
		Method:  method,
		Slots:   make([][]Slot, nPos),
	}
	for j := range p.Slots {
		p.Slots[j] = make([]Slot, nLayers)
	}

	var total float64
	for _, t := range feed {
		total += t.Weight
	}
	if total == 0 || nPos == 0 || nLayers == 0 {
		return p
	}
	cellCap := total / float64(nPos*nLayers)

	order := fillOrder(method, nPos, nLayers)

	// Наполняем ячейки временным потоком в порядке укладки. Один рейс может
	// занять несколько ячеек, а одна ячейка может смешать хвост одного рейса с
	// головой следующего; содержание ячейки - взвешенное по массе среднее того,
	// что в неё попало.
	fi := 0
	rem := feed[0].Weight
	for _, c := range order {
		need := cellCap
		var sumWG, sumW float64
		for need > 1e-9 && fi < len(feed) {
			take := need
			if rem < take {
				take = rem
			}
			sumWG += feed[fi].AuGrade * take
			sumW += take
			need -= take
			rem -= take
			if rem <= 1e-9 {
				fi++
				if fi < len(feed) {
					rem = feed[fi].Weight
				}
			}
		}
		if sumW > 0 {
			p.Slots[c.pos][c.layer] = Slot{Grade: sumWG / sumW, Weight: sumW}
		}
	}
	return p
}

// fillOrder задаёт порядок, в котором стакер наполняет ячейки. От него зависит,
// вдоль какой оси штабеля растёт «время укладки»:
//
//   - cone-ply: по позициям. Целое сечение наполняется до того, как стакер
//     продвинется, поэтому время растёт ВДОЛЬ длины: каждый столбец держит
//     непрерывный участок временного потока - только соседние рейсы.
//   - chevron: по слоям, змейкой. Каждый слой - проход во всю длину с
//     чередованием направления, поэтому время растёт ВВЕРХ по слоям: столбец
//     берёт по одной ячейке из каждого слоя, то есть рейсы со всего времени
//     формирования штабеля.
func fillOrder(method string, nPos, nLayers int) []cellRef {
	order := make([]cellRef, 0, nPos*nLayers)
	switch method {
	case ConePly:
		for j := 0; j < nPos; j++ {
			for k := 0; k < nLayers; k++ {
				order = append(order, cellRef{j, k})
			}
		}
	default: // Chevron
		for k := 0; k < nLayers; k++ {
			if k%2 == 0 {
				for j := 0; j < nPos; j++ {
					order = append(order, cellRef{j, k})
				}
			} else {
				for j := nPos - 1; j >= 0; j-- {
					order = append(order, cellRef{j, k})
				}
			}
		}
	}
	return order
}

// Reclaim отбирает штабель в заданном направлении и возвращает выходной поток,
// подаваемый на фабрику. Усреднение возникает, только когда рез идёт ПОПЕРЁК
// направления, вдоль которого штабель набирался во времени:
//
//   - across: рез поперёк слоёв - каждый срез это вертикальный столбец (все
//     слои одной позиции). Усредняет шевронную укладку (время растёт по слоям).
//   - peel: снятие слой за слоем - каждый срез это горизонтальный ряд (все
//     позиции одного слоя). Усредняет конусную укладку (время растёт по длине).
//
// При несовпадении направления отбора и укладки срез забирает непрерывный по
// времени участок, и усреднения не происходит даже при аккуратной укладке.
func (p Pile) Reclaim(mode string) []Slice {
	if mode == ReclaimPeel {
		// Снятие слоями: срез k - весь горизонтальный ряд (все позиции слоя k).
		out := make([]Slice, 0, p.NLayers)
		for k := 0; k < p.NLayers; k++ {
			var sumWG, sumW float64
			for j := 0; j < p.NPos; j++ {
				s := p.Slots[j][k]
				sumWG += s.Grade * s.Weight
				sumW += s.Weight
			}
			if sumW > 0 {
				out = append(out, Slice{Pos: k, Grade: sumWG / sumW, Weight: sumW})
			}
		}
		return out
	}

	// across: рез поперёк слоёв - срез j это вертикальный столбец (все слои
	// позиции j).
	out := make([]Slice, 0, p.NPos)
	for j := 0; j < p.NPos; j++ {
		var sumWG, sumW float64
		for k := 0; k < p.NLayers; k++ {
			s := p.Slots[j][k]
			sumWG += s.Grade * s.Weight
			sumW += s.Weight
		}
		if sumW > 0 {
			out = append(out, Slice{Pos: j, Grade: sumWG / sumW, Weight: sumW})
		}
	}
	return out
}
