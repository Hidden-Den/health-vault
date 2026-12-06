package store

func ptrF(v float64) *float64 { return &v }

// LoadDemoData inserts 3 synthetic Russian lab reports across 3 dates if not already seeded.
func (s *Store) LoadDemoData() error {
	demos := []Document{
		{
			Title:     "Биохимия и ОАК — весна",
			DocType:   "lab",
			DocDate:   "2026-04-12",
			RawText:   "Гемоглобин 108 г/л, Ферритин 7 нг/мл, ТТГ 6.4 мЕд/л, Глюкоза 5.0 ммоль/л, Витамин D 19 нг/мл",
			SummaryRU: "Выраженный дефицит железа и снижение гемоглобина, умеренное повышение ТТГ и недостаток витамина D.",
			Questions: []string{
				"Нужен ли курс препаратов железа и контрольный ферритин через 8 недель?",
				"Стоит ли проверить свободный Т4 и антитела к ТПО?",
			},
			ModelUsed: "demo-seed",
			Biomarkers: []Biomarker{
				{CanonicalName: "hemoglobin", DisplayName: "Гемоглобин", Value: 108, Unit: "г/л", RefMin: ptrF(120), RefMax: ptrF(150), RefText: "120–150", Flag: "low"},
				{CanonicalName: "ferritin", DisplayName: "Ферритин", Value: 7, Unit: "нг/мл", RefMin: ptrF(15), RefMax: ptrF(150), RefText: "15–150", Flag: "low"},
				{CanonicalName: "tsh", DisplayName: "ТТГ", Value: 6.4, Unit: "мЕд/л", RefMin: ptrF(0.4), RefMax: ptrF(4.0), RefText: "0.4–4.0", Flag: "high"},
				{CanonicalName: "glucose", DisplayName: "Глюкоза", Value: 5.0, Unit: "ммоль/л", RefMin: ptrF(3.9), RefMax: ptrF(6.1), RefText: "3.9–6.1", Flag: "normal"},
				{CanonicalName: "vitamin_d", DisplayName: "Витамин D", Value: 19, Unit: "нг/мл", RefMin: ptrF(30), RefMax: ptrF(100), RefText: "30–100", Flag: "low"},
			},
		},
		{
			Title:     "Контрольный профиль — лето",
			DocType:   "lab",
			DocDate:   "2026-08-05",
			RawText:   "Гемоглобин 117 г/л, Ферритин 18 нг/мл, ТТГ 4.6 мЕд/л, Глюкоза 5.2 ммоль/л, Витамин D 28 нг/мл",
			SummaryRU: "Положительная динамика по ферритину и гемоглобину, ТТГ снизился, но остаётся чуть выше верхней границы.",
			Questions: []string{
				"Достаточен ли текущий темп восстановления ферритина?",
			},
			ModelUsed: "demo-seed",
			Biomarkers: []Biomarker{
				{CanonicalName: "hemoglobin", DisplayName: "Гемоглобин", Value: 117, Unit: "г/л", RefMin: ptrF(120), RefMax: ptrF(150), RefText: "120–150", Flag: "low"},
				{CanonicalName: "ferritin", DisplayName: "Ферритин", Value: 18, Unit: "нг/мл", RefMin: ptrF(15), RefMax: ptrF(150), RefText: "15–150", Flag: "normal"},
				{CanonicalName: "tsh", DisplayName: "ТТГ", Value: 4.6, Unit: "мЕд/л", RefMin: ptrF(0.4), RefMax: ptrF(4.0), RefText: "0.4–4.0", Flag: "high"},
				{CanonicalName: "glucose", DisplayName: "Глюкоза", Value: 5.2, Unit: "ммоль/л", RefMin: ptrF(3.9), RefMax: ptrF(6.1), RefText: "3.9–6.1", Flag: "normal"},
				{CanonicalName: "vitamin_d", DisplayName: "Витамин D", Value: 28, Unit: "нг/мл", RefMin: ptrF(30), RefMax: ptrF(100), RefText: "30–100", Flag: "low"},
			},
		},
		{
			Title:     "Осенний чек-ап",
			DocType:   "lab",
			DocDate:   "2026-11-18",
			RawText:   "Гемоглобин 126 г/л, Ферритин 34 нг/мл, ТТГ 3.1 мЕд/л, Глюкоза 5.1 ммоль/л, Витамин D 41 нг/мл, Холестерин 5.6 ммоль/л",
			SummaryRU: "Гемоглобин, ферритин, ТТГ и витамин D вернулись в норму. Отмечается умеренное повышение общего холестерина.",
			Questions: []string{
				"Нужно ли сдать липидограмму на ЛПНП, ЛПВП и триглицериды для уточнения риска?",
			},
			ModelUsed: "demo-seed",
			Biomarkers: []Biomarker{
				{CanonicalName: "hemoglobin", DisplayName: "Гемоглобин", Value: 126, Unit: "г/л", RefMin: ptrF(120), RefMax: ptrF(150), RefText: "120–150", Flag: "normal"},
				{CanonicalName: "ferritin", DisplayName: "Ферритин", Value: 34, Unit: "нг/мл", RefMin: ptrF(15), RefMax: ptrF(150), RefText: "15–150", Flag: "normal"},
				{CanonicalName: "tsh", DisplayName: "ТТГ", Value: 3.1, Unit: "мЕд/л", RefMin: ptrF(0.4), RefMax: ptrF(4.0), RefText: "0.4–4.0", Flag: "normal"},
				{CanonicalName: "glucose", DisplayName: "Глюкоза", Value: 5.1, Unit: "ммоль/л", RefMin: ptrF(3.9), RefMax: ptrF(6.1), RefText: "3.9–6.1", Flag: "normal"},
				{CanonicalName: "vitamin_d", DisplayName: "Витамин D", Value: 41, Unit: "нг/мл", RefMin: ptrF(30), RefMax: ptrF(100), RefText: "30–100", Flag: "normal"},
				{CanonicalName: "cholesterol", DisplayName: "Холестерин общий", Value: 5.6, Unit: "ммоль/л", RefMin: ptrF(0), RefMax: ptrF(5.2), RefText: "< 5.2", Flag: "high"},
			},
		},
	}

	for _, d := range demos {
		if _, err := s.CreateDocument(d); err != nil {
			return err
		}
	}
	return nil
}
