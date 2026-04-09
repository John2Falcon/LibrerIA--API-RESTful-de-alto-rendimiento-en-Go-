package seed

import (
	"log"

	"librerai/internal/index"
	"librerai/internal/models"
)

// Load inserta libros de ejemplo si el índice está vacío
func Load(idx *index.Index) error {
	count, err := idx.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		log.Printf("📚 Índice ya tiene %d libros, omitiendo seed.", count)
		return nil
	}

	books := sampleBooks()
	if err := idx.IndexBooks(books); err != nil {
		return err
	}
	log.Printf("✅ %d libros de ejemplo indexados.", len(books))
	return nil
}

func sampleBooks() []models.Book {
	return []models.Book{
		{
			ID: "book-001", Title: "Cien años de soledad",
			Author: "Gabriel García Márquez", Publisher: "Sudamericana",
			ISBN: "978-0307474728", Year: 1967, Pages: 432,
			Price: 320.00, Rating: 4.9, Language: "Español", Stock: 15,
			Categories: []string{"Literatura latinoamericana", "Realismo mágico"},
			Tags:        []string{"clásico", "colombia", "buendía"},
			Description: "La historia de la familia Buendía en el mítico pueblo de Macondo, una obra cumbre del realismo mágico latinoamericano.",
		},
		{
			ID: "book-002", Title: "El amor en los tiempos del cólera",
			Author: "Gabriel García Márquez", Publisher: "Oveja Negra",
			ISBN: "978-0307389732", Year: 1985, Pages: 348,
			Price: 280.00, Rating: 4.7, Language: "Español", Stock: 8,
			Categories: []string{"Literatura latinoamericana", "Romance"},
			Tags:        []string{"amor", "colombia", "caribe"},
			Description: "Una historia de amor que trasciende el tiempo, ambientada en el Caribe colombiano de finales del siglo XIX.",
		},
		{
			ID: "book-003", Title: "Ficciones",
			Author: "Jorge Luis Borges", Publisher: "Emecé",
			ISBN: "978-0802130303", Year: 1944, Pages: 208,
			Price: 250.00, Rating: 4.8, Language: "Español", Stock: 12,
			Categories: []string{"Cuento", "Fantástico", "Literatura argentina"},
			Tags:        []string{"laberintos", "borges", "filosófico"},
			Description: "Colección de cuentos que exploran laberintos, espejos, bibliotecas infinitas y el tiempo circular.",
		},
		{
			ID: "book-004", Title: "El Aleph",
			Author: "Jorge Luis Borges", Publisher: "Losada",
			ISBN: "978-0142437889", Year: 1949, Pages: 224,
			Price: 240.00, Rating: 4.7, Language: "Español", Stock: 10,
			Categories: []string{"Cuento", "Fantástico"},
			Tags:        []string{"infinito", "metafísica", "borges"},
			Description: "Cuentos que exploran el infinito, la identidad y el tiempo a través de situaciones fantásticas.",
		},
		{
			ID: "book-005", Title: "La casa de los espíritus",
			Author: "Isabel Allende", Publisher: "Plaza & Janés",
			ISBN: "978-0553383805", Year: 1982, Pages: 448,
			Price: 310.00, Rating: 4.6, Language: "Español", Stock: 7,
			Categories: []string{"Realismo mágico", "Literatura chilena"},
			Tags:        []string{"chile", "familia", "dictadura"},
			Description: "Saga familiar que retrata la historia de Chile a través de cuatro generaciones de mujeres con poderes sobrenaturales.",
		},
		{
			ID: "book-006", Title: "Pedro Páramo",
			Author: "Juan Rulfo", Publisher: "Fondo de Cultura Económica",
			ISBN: "978-9681605308", Year: 1955, Pages: 124,
			Price: 180.00, Rating: 4.8, Language: "Español", Stock: 20,
			Categories: []string{"Novela", "Literatura mexicana"},
			Tags:        []string{"méxico", "muertos", "comala"},
			Description: "Juan Preciado viaja a Comala en busca de su padre Pedro Páramo, encontrando un pueblo habitado por murmullos y fantasmas.",
		},
		{
			ID: "book-007", Title: "Don Quijote de la Mancha",
			Author: "Miguel de Cervantes", Publisher: "Real Academia Española",
			ISBN: "978-8420412146", Year: 1605, Pages: 1376,
			Price: 520.00, Rating: 4.9, Language: "Español", Stock: 5,
			Categories: []string{"Clásico", "Literatura española"},
			Tags:        []string{"españa", "caballería", "cervantes"},
			Description: "Las aventuras del ingenioso hidalgo Don Quijote y su fiel escudero Sancho Panza. La primera novela moderna de la literatura occidental.",
		},
		{
			ID: "book-008", Title: "Rayuela",
			Author: "Julio Cortázar", Publisher: "Sudamericana",
			ISBN: "978-9500803427", Year: 1963, Pages: 560,
			Price: 350.00, Rating: 4.7, Language: "Español", Stock: 9,
			Categories: []string{"Novela experimental", "Literatura argentina"},
			Tags:        []string{"paris", "experimental", "jazz"},
			Description: "Novela revolucionaria que puede leerse de múltiples formas, explorando el amor y la búsqueda existencial entre Buenos Aires y París.",
		},
		{
			ID: "book-009", Title: "El túnel",
			Author: "Ernesto Sabato", Publisher: "Sur",
			ISBN: "978-0307475602", Year: 1948, Pages: 168,
			Price: 195.00, Rating: 4.5, Language: "Español", Stock: 11,
			Categories: []string{"Novela", "Psicológica", "Literatura argentina"},
			Tags:        []string{"obsesión", "crimen", "existencialismo"},
			Description: "Un pintor confiesa haber asesinado a la única mujer que pudo comprenderlo, en una narración oscura sobre la soledad y la obsesión.",
		},
		{
			ID: "book-010", Title: "Los detectives salvajes",
			Author: "Roberto Bolaño", Publisher: "Anagrama",
			ISBN: "978-8433913877", Year: 1998, Pages: 640,
			Price: 420.00, Rating: 4.6, Language: "Español", Stock: 6,
			Categories: []string{"Novela", "Literatura chilena"},
			Tags:        []string{"poesía", "bohemia", "viaje"},
			Description: "Dos jóvenes poetas mexicanos rastrean a la misteriosa Cesárea Tinajero, fundadora del movimiento viscerralista.",
		},
		{
			ID: "book-011", Title: "Clean Code",
			Author: "Robert C. Martin", Publisher: "Prentice Hall",
			ISBN: "978-0132350884", Year: 2008, Pages: 431,
			Price: 650.00, Rating: 4.7, Language: "Inglés", Stock: 25,
			Categories: []string{"Programación", "Ingeniería de software"},
			Tags:        []string{"código limpio", "refactoring", "best practices"},
			Description: "Guía indispensable sobre cómo escribir código limpio, mantenible y profesional. Principios y patrones para programadores.",
		},
		{
			ID: "book-012", Title: "The Go Programming Language",
			Author: "Alan Donovan", Publisher: "Addison-Wesley",
			ISBN: "978-0134190440", Year: 2015, Pages: 380,
			Price: 720.00, Rating: 4.8, Language: "Inglés", Stock: 18,
			Categories: []string{"Programación", "Go"},
			Tags:        []string{"golang", "backend", "concurrencia"},
			Description: "La referencia definitiva para aprender Go. Cubre desde los fundamentos hasta patrones avanzados de concurrencia.",
		},
		{
			ID: "book-013", Title: "Designing Data-Intensive Applications",
			Author: "Martin Kleppmann", Publisher: "O'Reilly",
			ISBN: "978-1449373320", Year: 2017, Pages: 616,
			Price: 780.00, Rating: 4.9, Language: "Inglés", Stock: 14,
			Categories: []string{"Bases de datos", "Arquitectura"},
			Tags:        []string{"distributed systems", "databases", "streaming"},
			Description: "Explora los principios fundamentales de los sistemas de datos modernos: bases de datos, streams y arquitecturas distribuidas.",
		},
		{
			ID: "book-014", Title: "Sapiens: De animales a dioses",
			Author: "Yuval Noah Harari", Publisher: "Debate",
			ISBN: "978-0062316097", Year: 2011, Pages: 496,
			Price: 380.00, Rating: 4.8, Language: "Español", Stock: 30,
			Categories: []string{"Historia", "Divulgación científica"},
			Tags:        []string{"humanidad", "evolución", "historia"},
			Description: "Una breve historia de la humanidad que explora cómo Homo Sapiens conquistó el mundo gracias a su capacidad de cooperar.",
		},
		{
			ID: "book-015", Title: "El nombre de la rosa",
			Author: "Umberto Eco", Publisher: "Lumen",
			ISBN: "978-0156001311", Year: 1980, Pages: 592,
			Price: 390.00, Rating: 4.6, Language: "Español", Stock: 8,
			Categories: []string{"Novela histórica", "Misterio"},
			Tags:        []string{"medioevo", "biblioteca", "monastero"},
			Description: "Un monje franciscano investiga una serie de misteriosas muertes en una abadía medieval que esconde secretos en su biblioteca.",
		},
		{
			ID: "book-016", Title: "1984",
			Author: "George Orwell", Publisher: "Destino",
			ISBN: "978-8423340880", Year: 1949, Pages: 328,
			Price: 220.00, Rating: 4.8, Language: "Español", Stock: 22,
			Categories: []string{"Distopía", "Ciencia ficción clásica"},
			Tags:        []string{"totalitarismo", "vigilancia", "libertad"},
			Description: "En Oceanía, Winston Smith lucha por preservar su humanidad bajo la mirada omnipresente del Gran Hermano.",
		},
		{
			ID: "book-017", Title: "El principito",
			Author: "Antoine de Saint-Exupéry", Publisher: "Salamandra",
			ISBN: "978-8498381498", Year: 1943, Pages: 96,
			Price: 150.00, Rating: 4.9, Language: "Español", Stock: 45,
			Categories: []string{"Fábula", "Literatura francesa", "Infantil"},
			Tags:        []string{"infancia", "amor", "planetas"},
			Description: "Un piloto encuentra en el desierto a un niño que viene de otro planeta. Reflexión atemporal sobre la amistad y los valores esenciales.",
		},
		{
			ID: "book-018", Title: "Crimen y castigo",
			Author: "Fiódor Dostoyevski", Publisher: "Alianza Editorial",
			ISBN: "978-8420651774", Year: 1866, Pages: 640,
			Price: 290.00, Rating: 4.7, Language: "Español", Stock: 13,
			Categories: []string{"Novela psicológica", "Literatura rusa"},
			Tags:        []string{"crimen", "culpa", "rusia"},
			Description: "Raskolnikov, un joven estudiante, comete un crimen y vive el tormento de la culpa y la búsqueda de redención.",
		},
		{
			ID: "book-019", Title: "Beloved",
			Author: "Toni Morrison", Publisher: "Vintage",
			ISBN: "978-1400033416", Year: 1987, Pages: 324,
			Price: 340.00, Rating: 4.7, Language: "Inglés", Stock: 7,
			Categories: []string{"Novela", "Literatura afroamericana"},
			Tags:        []string{"esclavitud", "trauma", "fantasma"},
			Description: "Una antigua esclava es atormentada por el fantasma de su hija muerta en el Ohio posguerra civil americana.",
		},
		{
			ID: "book-020", Title: "El Quijote para niños",
			Author: "Miguel de Cervantes (adapt.)", Publisher: "Alfaguara",
			ISBN: "978-8420460536", Year: 2004, Pages: 128,
			Price: 130.00, Rating: 4.4, Language: "Español", Stock: 17,
			Categories: []string{"Infantil", "Clásico adaptado"},
			Tags:        []string{"niños", "aventura", "caballería"},
			Description: "Adaptación ilustrada de las aventuras de Don Quijote y Sancho Panza para lectores jóvenes.",
		},
		{
			ID: "book-021", Title: "Arquitectura limpia",
			Author: "Robert C. Martin", Publisher: "Anaya Multimedia",
			ISBN: "978-8441541818", Year: 2018, Pages: 432,
			Price: 580.00, Rating: 4.6, Language: "Español", Stock: 16,
			Categories: []string{"Programación", "Arquitectura de software"},
			Tags:        []string{"SOLID", "clean architecture", "patrones"},
			Description: "Principios y prácticas para crear sistemas de software robustos y mantenibles con una arquitectura que separa responsabilidades.",
		},
		{
			ID: "book-022", Title: "Homo Deus",
			Author: "Yuval Noah Harari", Publisher: "Debate",
			ISBN: "978-8499926681", Year: 2015, Pages: 464,
			Price: 360.00, Rating: 4.6, Language: "Español", Stock: 19,
			Categories: []string{"Divulgación", "Futuro", "Historia"},
			Tags:        []string{"inteligencia artificial", "posthumanismo", "datos"},
			Description: "Harari explora el futuro de la humanidad cuando la inmortalidad, la felicidad y la inteligencia divina estén al alcance.",
		},
		{
			ID: "book-023", Title: "El código Da Vinci",
			Author: "Dan Brown", Publisher: "Umbriel",
			ISBN: "978-8489367890", Year: 2003, Pages: 512,
			Price: 240.00, Rating: 4.1, Language: "Español", Stock: 28,
			Categories: []string{"Thriller", "Misterio"},
			Tags:        []string{"vaticano", "leonardo", "suspense"},
			Description: "Robert Langdon descifra un misterio que conecta el asesinato de un conservador del Louvre con secretos del Opus Dei.",
		},
		{
			ID: "book-024", Title: "La sombra del viento",
			Author: "Carlos Ruiz Zafón", Publisher: "Planeta",
			ISBN: "978-8408163435", Year: 2001, Pages: 560,
			Price: 310.00, Rating: 4.7, Language: "Español", Stock: 11,
			Categories: []string{"Novela", "Misterio", "Literatura española"},
			Tags:        []string{"barcelona", "libros", "franquismo"},
			Description: "Daniel Sempere descubre un libro olvidado de Julián Carax y empieza a investigar al misterioso personaje que destruye sus obras.",
		},
		{
			ID: "book-025", Title: "Dune",
			Author: "Frank Herbert", Publisher: "Debolsillo",
			ISBN: "978-8497595445", Year: 1965, Pages: 896,
			Price: 420.00, Rating: 4.8, Language: "Español", Stock: 20,
			Categories: []string{"Ciencia ficción", "Épica"},
			Tags:        []string{"arrakis", "especia", "mesías"},
			Description: "En el planeta desértico Arrakis, Paul Atreides lidera una revolución contra el Imperio Galáctico en una épica de ciencia ficción.",
		},
		{
			ID: "book-026", Title: "El alquimista",
			Author: "Paulo Coelho", Publisher: "Planeta",
			ISBN: "978-8408052944", Year: 1988, Pages: 208,
			Price: 195.00, Rating: 4.3, Language: "Español", Stock: 35,
			Categories: []string{"Autoayuda", "Fábula"},
			Tags:        []string{"leyenda personal", "destino", "viaje"},
			Description: "Santiago, un joven pastor andaluz, viaja hacia Egipto siguiendo un sueño recurrente sobre un tesoro escondido.",
		},
		{
			ID: "book-027", Title: "Harry Potter y la piedra filosofal",
			Author: "J.K. Rowling", Publisher: "Salamandra",
			ISBN: "978-8478884452", Year: 1997, Pages: 264,
			Price: 250.00, Rating: 4.8, Language: "Español", Stock: 40,
			Categories: []string{"Fantasía", "Juvenil"},
			Tags:        []string{"magia", "hogwarts", "brujería"},
			Description: "Harry Potter descubre en su undécimo cumpleaños que es un mago y es admitido en el Colegio Hogwarts de Magia y Hechicería.",
		},
		{
			ID: "book-028", Title: "Conversación en La Catedral",
			Author: "Mario Vargas Llosa", Publisher: "Seix Barral",
			ISBN: "978-8432209512", Year: 1969, Pages: 672,
			Price: 380.00, Rating: 4.5, Language: "Español", Stock: 6,
			Categories: []string{"Literatura peruana", "Novela política"},
			Tags:        []string{"perú", "dictadura", "corrupción"},
			Description: "Santiago Zavala y Ambrosio conversan sobre sus vidas entrelazadas durante la dictadura de Odría en Perú.",
		},
		{
			ID: "book-029", Title: "Kafka en la orilla",
			Author: "Haruki Murakami", Publisher: "Tusquets",
			ISBN: "978-8483832998", Year: 2002, Pages: 656,
			Price: 350.00, Rating: 4.6, Language: "Español", Stock: 9,
			Categories: []string{"Literatura japonesa", "Realismo mágico"},
			Tags:        []string{"japón", "identidad", "surrealista"},
			Description: "Dos historias paralelas: un adolescente que huye de casa y un anciano que pierde su memoria se entrelazan misteriosamente.",
		},
		{
			ID: "book-030", Title: "Midnight in Chernobyl",
			Author: "Adam Higginbotham", Publisher: "Simon & Schuster",
			ISBN: "978-1501134616", Year: 2019, Pages: 560,
			Price: 490.00, Rating: 4.8, Language: "Inglés", Stock: 12,
			Categories: []string{"No ficción", "Historia", "Ciencia"},
			Tags:        []string{"nuclear", "urss", "desastre"},
			Description: "La historia definitiva del desastre nuclear de Chernobyl, con testimonios inéditos y documentos desclasificados.",
		},
	}
}
