package generate

// Predefined datasets for generators

var (
	// Female first names
	FemNames = []string{
		"Julia", "Sophia", "Isabella", "Maria Eduarda", "Manuela", "Giovanna", "Alice", "Laura", "Luiza",
		"Beatriz", "Mariana", "Yasmin", "Gabriela", "Rafaela", "Maria Clara", "Maria Luiza", "Ana Clara",
		"Isabelle", "Lara", "Ana Luiza", "Letícia", "Ana Julia", "Valentina", "Nicole", "Sarah", "Vitória",
		"Isadora", "Lívia", "Helena", "Ana Beatriz", "Lorena", "Clara", "Larissa", "Emanuelly", "Heloisa",
		"Marina", "Melissa", "Gabrielly", "Eduarda", "Maria Fernanda", "Rebeca", "Amanda", "Alícia", "Bianca",
		"Lavínia", "Fernanda", "Ester", "Carolina", "Emily", "Cecília", "Maria Júlia", "Pietra", "Ana Carolina",
		"Milena", "Marcela", "Laís", "Natália", "Maria", "Bruna", "Camila", "Luana", "Ana Laura", "Catarina",
		"Maria Vitória", "Maria Alice", "Olivia", "Agatha", "Mirella", "Sophie", "Stella", "Stefany", "Isabel",
		"Kamilly", "Elisa", "Luna", "Eloá", "Joana", "Mariane", "Bárbara", "Juliana", "Rayssa", "Alana",
		"Ana Sophia", "Ana Lívia", "Caroline", "Brenda", "Evelyn", "Débora", "Raquel", "Maitê", "Ana",
		"Nina", "Maria Sophia", "Maria Cecília", "Luísa", "Antonella", "Jennifer", "Betina", "Mariah", "Sabrina",
		"Emma", "Ava", "Mia", "Amelia", "Harper", "Evelyn", "Abigail", "Ella", "Scarlett", "Grace", "Chloe",
	}

	// Male first names
	MascNames = []string{
		"Miguel", "Davi", "Gabriel", "Arthur", "Lucas", "Matheus", "Pedro", "Guilherme", "Gustavo",
		"Rafael", "Felipe", "Bernardo", "Enzo", "Nicolas", "João Pedro", "Pedro Henrique", "Cauã",
		"Vitor", "Eduardo", "Daniel", "Henrique", "Murilo", "Vinicius", "Samuel", "Pietro", "João Vitor",
		"Leonardo", "Caio", "Heitor", "Lorenzo", "Isaac", "Lucca", "Thiago", "João Gabriel", "João",
		"Theo", "Bruno", "Bryan", "Carlos Eduardo", "Luiz Felipe", "Breno", "Emanuel", "Ryan",
		"Vitor Hugo", "Yuri", "Benjamin", "Erick", "Enzo Gabriel", "Fernando", "Joaquim", "André",
		"Tomás", "Francisco", "Rodrigo", "Igor", "Antonio", "Ian", "Luiz Otávio", "Juan", "João Guilherme",
		"Diogo", "Otávio", "Nathan", "Calebe", "Danilo", "Luan", "Luiz Henrique", "Kaique", "Alexandre",
		"João Miguel", "Iago", "Ricardo", "Raul", "Marcelo", "Julio César", "Cauê", "Benício", "Vitor Gabriel",
		"Augusto", "Pedro Lucas", "Luiz Gustavo", "Giovanni", "Renato", "Diego", "João Paulo", "Renan",
		"Luiz Fernando", "Anthony", "Lucas Gabriel", "Thales", "Luiz Miguel", "Henry", "Marcos Vinicius",
		"Kevin", "Levi", "Enrico", "João Lucas", "Hugo", "Luiz Guilherme", "Matheus Henrique",
		"Liam", "Noah", "Oliver", "James", "William", "Elijah", "Alexander", "Mason", "Michael", "Ethan",
	}

	// Surnames
	Surnames = []string{
		"Silva", "Santos", "Oliveira", "Souza", "Rodrigues", "Ferreira", "Alves", "Pereira", "Lima",
		"Gomes", "Costa", "Ribeiro", "Martins", "Carvalho", "Almeida", "Lopes", "Soares", "Fernandes",
		"Vieira", "Barbosa", "Rocha", "Dias", "Nascimento", "Andrade", "Moreira", "Nunes", "Marques",
		"Machado", "Mendes", "Freitas", "Cardoso", "Ramos", "Gonçalves", "Santana", "Teixeira",
		"Cezario", "Araújo", "Castro", "Pinto", "Monteiro", "Moura", "Cavalcanti", "Duarte", "Moraes",
		"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis", "Rodriguez",
		"Martinez", "Hernandez", "Lopez", "Gonzalez", "Wilson", "Anderson", "Thomas", "Taylor", "Moore",
	}

	// Brazilian and World Cities
	Cities = []string{
		"São Paulo", "Rio de Janeiro", "Belo Horizonte", "Brasília", "Salvador", "Curitiba", "Fortaleza",
		"Recife", "Porto Alegre", "Manaus", "Belém", "Goiânia", "Campinas", "São Luís", "São Gonçalo",
		"Maceió", "Duque de Caxias", "Natal", "Teresina", "São Bernardo do Campo", "Campo Grande",
		"Osasco", "Santo André", "João Pessoa", "Jaboatão dos Guararapes", "Contagem", "São José dos Campos",
		"Uberlândia", "Sorocaba", "Ribeirão Preto", "Cuiabá", "Feira de Santana", "Joinville", "Juiz de Fora",
		"Londrina", "Niterói", "Anápolis", "Florianópolis", "Santos", "Vila Velha", "Ouro Preto", "Ouro Branco",
		"New York", "London", "Tokyo", "Paris", "Berlin", "Toronto", "Sydney", "Madrid", "Rome", "Lisbon",
	}

	// Brazilian State Data
	BrazilianStates = []struct {
		Name string
		Abbr string
	}{
		{"Acre", "AC"}, {"Alagoas", "AL"}, {"Amapá", "AP"}, {"Amazonas", "AM"},
		{"Bahia", "BA"}, {"Ceará", "CE"}, {"Distrito Federal", "DF"}, {"Espírito Santo", "ES"},
		{"Goiás", "GO"}, {"Maranhão", "MA"}, {"Mato Grosso", "MT"}, {"Mato Grosso do Sul", "MS"},
		{"Minas Gerais", "MG"}, {"Pará", "PA"}, {"Paraíba", "PB"}, {"Paraná", "PR"},
		{"Pernambuco", "PE"}, {"Piauí", "PI"}, {"Rio de Janeiro", "RJ"}, {"Rio Grande do Norte", "RN"},
		{"Rio Grande do Sul", "RS"}, {"Rondônia", "RO"}, {"Roraima", "RR"}, {"Santa Catarina", "SC"},
		{"São Paulo", "SP"}, {"Sergipe", "SE"}, {"Tocantins", "TO"},
	}

	// Countries
	Countries = []string{
		"Brasil", "Estados Unidos", "Portugal", "Alemanha", "França", "Reino Unido", "Canadá", "Japão",
		"Austrália", "Itália", "Espanha", "Argentina", "México", "Chile", "Colômbia", "Uruguai",
		"Holanda", "Suíça", "Suécia", "Noruega", "China", "Índia", "Coreia do Sul", "Nova Zelândia",
	}

	// Street Types
	StreetTypes = []string{
		"Rua", "Avenida", "Alameda", "Travessa", "Praça", "Rodovia", "Estrada", "Viela",
	}

	// Street Names
	StreetNames = []string{
		"das Flores", "Paulista", "Brasil", "Sete de Setembro", "XV de Novembro", "Amazonas",
		"Copacabana", "da Paz", "dos Andradas", "Tiradentes", "Independência", "Bela Vista",
		"São João", "Getúlio Vargas", "Santos Dumont", "Duque de Caxias", "Rui Barbosa", "Principal",
		"da Saudade", "Santa Catarina", "Minas Gerais", "Goiás", "das Acácias", "das Palmeiras",
	}

	// Company Names
	CompanyPrefixes = []string{
		"Alpha", "Beta", "Apex", "Nova", "Global", "Prime", "Tech", "Nexus", "Vertex", "Quantum",
		"Vanguard", "Delta", "Omni", "Solar", "Aero", "Pulse", "Cyber", "Mega", "Hyper", "Stellar",
	}

	CompanyRoots = []string{
		"Solutions", "Systems", "Technologies", "Logistics", "Digital", "Software", "Consulting",
		"Media", "Dynamics", "Enterprises", "Networks", "Labs", "Financial", "Health", "Energy", "Analytics",
	}

	CompanySuffixes = []string{
		"Ltda", "S.A.", "Inc", "LLC", "Corp", "Group", "Brasil", "International", "Partners", "Holdings",
	}

	// Job Titles
	JobTitles = []string{
		"Software Engineer", "Backend Developer", "Frontend Developer", "Full Stack Developer",
		"DevOps Engineer", "Data Scientist", "Data Analyst", "Product Manager", "Project Manager",
		"UI/UX Designer", "Graphic Designer", "QA Analyst", "Cybersecurity Specialist", "Database Administrator",
		"System Administrator", "Cloud Architect", "CTO", "CEO", "CFO", "Marketing Specialist",
		"Content Writer", "Sales Representative", "Account Executive", "Customer Support Specialist",
		"HR Manager", "Financial Analyst", "Operations Manager", "Medical Doctor", "Registered Nurse",
		"Civil Engineer", "Architect", "Teacher", "Lawyer", "Accountant", "Pharmacist",
	}

	// Email Domains
	EmailDomains = []string{
		"gmail.com", "outlook.com", "hotmail.com", "yahoo.com", "icloud.com",
		"proton.me", "empresa.com.br", "techcorp.io", "mail.com", "zoho.com",
	}

	// Top Level Domains
	TLDs = []string{
		"com", "com.br", "org", "net", "io", "dev", "app", "tech", "ai", "co", "me", "info",
	}

	// Currency Codes
	CurrencyCodes = []string{
		"BRL", "USD", "EUR", "GBP", "CAD", "AUD", "JPY", "CHF", "CNY", "ARS",
	}

	// Colors
	ColorMap = []struct {
		Name string
		Hex  string
		RGB  string
	}{
		{"Red", "#FF0000", "rgb(255, 0, 0)"},
		{"Green", "#00FF00", "rgb(0, 255, 0)"},
		{"Blue", "#0000FF", "rgb(0, 0, 255)"},
		{"Yellow", "#FFFF00", "rgb(255, 255, 0)"},
		{"Purple", "#800080", "rgb(128, 0, 128)"},
		{"Orange", "#FFA500", "rgb(255, 165, 0)"},
		{"Teal", "#008080", "rgb(0, 128, 128)"},
		{"Pink", "#FFC0CB", "rgb(255, 192, 203)"},
		{"Indigo", "#4B0082", "rgb(75, 0, 130)"},
		{"Cyan", "#00FFFF", "rgb(0, 255, 255)"},
		{"Emerald", "#2ECC71", "rgb(46, 204, 113)"},
		{"Dark Slate", "#2C3E50", "rgb(44, 62, 80)"},
		{"Coral", "#FF7F50", "rgb(255, 127, 80)"},
		{"Crimson", "#DC143C", "rgb(220, 20, 60)"},
		{"Gold", "#FFD700", "rgb(255, 215, 0)"},
	}

	// Word pool for sentences, paragraphs and lorem text
	Words = []string{
		"lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipiscing", "elit", "sed",
		"do", "eiusmod", "tempor", "incididunt", "ut", "labore", "et", "dolore", "magna", "aliqua",
		"enim", "ad", "minim", "veniam", "quis", "nostrud", "exercitation", "ullamco", "laboris",
		"nisi", "aliquip", "ex", "ea", "commodo", "consequat", "duis", "aute", "irure", "in",
		"reprehenderit", "voluptate", "velit", "esse", "cillum", "fugiat", "nulla", "pariatur",
		"excepteur", "sint", "occaecat", "cupidatat", "non", "proident", "sunt", "culpa", "qui",
		"officia", "deserunt", "mollit", "anim", "id", "est", "laborum", "vitae", "semper", "quis",
		"lectus", "arcu", "cursus", "mattis", "molestie", "aenean", "blandit", "massa", "enim",
		"faucibus", "ornare", "scelerisque", "fermentum", "duis", "convallis", "posuere", "morbi",
		"leo", "urna", "molestie", "at", "elementum", "eu", "facilisis", "sed", "odio", "morbi",
		"quis", "commodo", "odio", "aenean", "sed", "adipiscing", "diam", "donec", "adipiscing",
		"tristique", "risus", "nec", "feugiat", "in", "fermentum", "posuere", "urna", "nec",
	}

	// Common product names
	Products = []string{
		"Smartphone Galaxy Pro", "Notebook Ultra Slim", "Fone Bluetooth Noise Canceling",
		"Smartwatch Fit Plus", "Monitor 4K 27 Polegadas", "Teclado Mecânico RGB",
		"Mouse Sem Fio Ergonômico", "Cadeira Gamer Reclinável", "Mochila Impermeável para Notebook",
		"Cafeteira Expresso Automática", "Air Fryer Digital 4L", "Aspirador Robô Inteligente",
		"Smart TV 55 Polegadas 4K", "Caixa de Som Portátil Bluetooth", "Câmera de Segurança Wi-Fi",
		"Tablet 10 Polegadas", "Carregador Portátil PowerBank 20000mAh", "Suporte Articulado para Monitor",
		"Lâmpada Inteligente RGB", "Roteador Wi-Fi 6 Mesh", "Camiseta Algodão Premium",
		"Tênis de Corrida Leve", "Garrafa Térmica Inox 1L", "Óculos de Sol Polarizado",
	}

	// Categories
	Categories = []string{
		"Eletrônicos", "Informática", "Moda", "Casa & Cozinha", "Beleza & Cuidados",
		"Esportes & Lazer", "Livros", "Automotivo", "Brinquedos & Jogos", "Alimentos & Bebidas",
	}

	// File Extensions
	FileExtensions = []string{
		"pdf", "png", "jpg", "jpeg", "docx", "xlsx", "zip", "csv", "json", "mp4", "mp3", "txt", "svg",
	}

	// MIME Types
	MimeTypes = []string{
		"application/json", "application/pdf", "application/zip", "image/png",
		"image/jpeg", "image/webp", "image/svg+xml", "text/plain", "text/html",
		"text/csv", "audio/mpeg", "video/mp4",
	}

	// User Agents
	UserAgents = []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:127.0) Gecko/20100101 Firefox/127.0",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/126.0.6478.108 Mobile/15E148 Safari/604.1",
		"Mozilla/5.0 (Linux; Android 14; Pixel 8 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.6478.122 Mobile Safari/537.36",
	}
)
