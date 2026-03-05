package content

import "strings"

// ─── Profile ────────────────────────────────────────────────────────────────

type Profile struct {
	Name     string
	Title    string
	Location string
	Email    string
	Website  string
	Github   string
	LinkedIn string
	Bio      string
}

var MyProfile = Profile{
	Name:     "Nicolas Roy",
	Title:    "Étudiant en L3 Informatique / 42 Paris",
	Location: "Paris, France",
	Email:    "00.nicolas.roy@proton.me",
	Website:  "https://univ-edt.fr",
	Github:   "github.com/Nacolis",
	Bio:      `Bonjour, je suis Nicolas. Je suis étudiant en informatique à l'Université Paris 8 et à 42 Paris. Je suis aussi le créateur d'Univ-EDT, utilisée par plus de 40 000 étudiants : une application permettant de visualiser son emploi du temps de manière plus agréable et intuitive, et d'accéder à l'ensemble de la vie universitaire. Je suis particulièrement intéressé par la cybersécurité dans le domaine médical, un secteur que je trouve passionnant et où je pense pouvoir être vraiment utile.`,
}

// ─── Projects ───────────────────────────────────────────────────────────────

type Project struct {
	Name            string
	Types           []string
	Description     string
	LongDescription string
	Tech            []string
	URL             string
	// ASCII art illustration (optional).
	// Each line ≤ 50 chars
	ASCII string
}

func (p Project) AsciiWidth() int {
	w := 0
	for _, line := range strings.Split(p.ASCII, "\n") {
		if len(line) > w {
			w = len(line)
		}
	}
	return w
}

func (p Project) AsciiHeight() int {
	if p.ASCII == "" {
		return 0
	}
	return len(strings.Split(p.ASCII, "\n"))
}

var MyProjects = []Project{
	{
		Name:        "⭐️ Univ-EDT",
		Types:       []string{"Favorite", "Personal"},
		Description: "Univ EDT est une application conçue pour faciliter la lecture d'emplois du temps et l’accès aux informations liées à la vie sur les campus.",
		LongDescription: `Ce projet, initialement développé pour un usage personnel, a rapidement gagné en popularité, atteignant plus de 40 000 utilisateurs. L'application offre une interface moderne pour visualiser les emplois du temps universitaires, avec des fonctionnalités telles que les notifications de cours à venir, l'accès aux actualités et aux événements du campus. Univ-EDT est aujourd'hui un outil incontournable dans la vie étudiante de nombreux utilisateurs, et je suis fier de l'impact positif qu'elle a eu sur la communauté universitaire.
		Pour moi, ça a aussi été mon premier projet à grande échelle, et j'ai énormément appris en le développant, que ce soit sur les aspects techniques (backend FastAPI, base de données PostgreSQL, client Flutter, récupération de données via rétro-engineering de l'API ADE, utilisation d'outils cloud AWS, Google Cloud, VPS, et surtout la mise en place d'un réel environnement de production avec des pipelines CI/CD, de la conteneurisation, etc.) ou sur la gestion de projet (écoute des utilisateurs, itérations basées sur les retours, gestion de la croissance, questions légales). C'est un projet qui me tient particulièrement à cœur et qui a vraiment marqué mon parcours de développeur, et que je prévois d'open-sourcer prochainement.`,
		Tech: []string{"Python", "Flutter", "FastAPI", "PostgreSQL", "Redis", "Go", "CI/CD", "Nginx", "Docker", "AWS", "GCP", "Figma"},
		URL:  "https://univ-edt.fr",
		ASCII: `
      .——————————.
      | Univ EDT |
      |——————————|
      |          |
      |   [📅]   |
      |   10:00  |
      |          |
      '——————————'
  `,
	},
	{
		Name:            "🚘 Voiture télécommandée 5G",
		Types:           []string{"Personal", "Favorite"},
		Description:     "Une voiture télécommandée en 5G avec flux vidéo en temps réel et contrôle à faible latence.",
		LongDescription: `J'ai construit une voiture télécommandée qui utilise la connectivité 5G/4G pour permettre un contrôle à distance avec un flux vidéo en temps réel. Le projet impliquait l'intégration de divers composants, notamment une caméra pour le streaming vidéo, un microcontrôleur pour le contrôle de la voiture et un module 5G pour la communication. L'objectif était de créer une expérience de conduite à distance fluide et réactive, même à des distances considérables. Ce projet m'a permis d'explorer les moyens de communication dans le domaine de l'IoT et de la robotique, et a été un réel défi technique pour assurer une faible latence et une bonne qualité vidéo sur un réseau mobile, avec un Raspberry Pi limité en ressources pour l'encodage vidéo.`,
		Tech:            []string{"Python", "Raspberry Pi", "Arduino", "MQTT", "Fusion 360", "Impression 3D"},
		URL:             "https://youtu.be/YUaEsnGTD3w",
		ASCII: `
  [+] ~ 5G ~  |
             [O]
           .--|--.
          (o)---(o)
		  `,
	}, {
		Name:            "Compilateur OCaml -> MIPS",
		Types:           []string{"School", "Favorite"},
		Description:     "Un compilateur en OCaml qui traduit un langage de haut niveau vers du code MIPS.",
		LongDescription: `Dans le cadre du cours de compilation, j'ai développé un compilateur en OCaml qui traduit un langage de haut niveau vers du code MIPS. Le projet impliquait la mise en place d'un pipeline de compilation complet, comprenant l'analyse lexicale, l'analyse syntaxique et enfin la génération de code MIPS. Ce projet m'a permis de comprendre les différentes étapes du processus de compilation et les défis associés à la traduction d'un langage de haut niveau vers un langage machine. C'était très intéressant, et je comprends maintenant beaucoup mieux le fonctionnement interne des compilateurs et des architectures matérielles.`,
		Tech:            []string{"OCaml", "MIPS", "Compilation", "Assembleur"},
		URL:             "https://github.com/Nacolis/L3_Ocaml_compiler",
		ASCII: `
	  | | |
	 .-----.
	-|MIPS |-
	-| CPU |-
	 '-----'
	  | | |

  `,
	}, {
		Name:        "🔐 Shhh_project - E2E encryption messaging app",
		Types:       []string{"School", "Favorite"},
		Description: "Un projet complet (backend + client) de messagerie chiffrée de bout en bout pour apprendre les bases de la cryptographie et de la sécurité des applications.",
		LongDescription: `Pour le cours de L3 Introduction à la cybersécurité, j'ai développé en équipe un projet complet de messagerie chiffrée de bout en bout entre deux clients ou en groupe, comprenant à la fois le backend (Flask + MariaDB) et le client (application Flutter). L'objectif était d'apprendre les bases de la cryptographie. Ce projet a été une vraie confirmation de mon intérêt pour la cybersécurité : j'ai appris le fonctionnement complet des meilleures applications de messagerie sécurisée, comme Signal, les différents protocoles de chiffrement, les bonnes pratiques pour sécuriser une application, et les différentes attaques possibles sur ce type d'application.
		Le projet implémente : l'échange de clés (DH), le chiffrement des messages (AES-256), la signature des messages pour garantir l'authenticité (RSA), le hachage et la dérivation de clés (SHA-256), et des mesures de sécurité pour protéger contre les attaques courantes.
		C'était un projet très enrichissant qui m'a permis de vraiment comprendre les enjeux de la sécurité dans les applications de messagerie, et qui a renforcé mon intérêt pour la cybersécurité.`,
		URL: "https://github.com/Nacolis/shhh_project",
		ASCII: `
      .——————————.
      |   Shhh   |
      |——————————|
      |          |
      |   [🔐]   |
      |    E2E   |
      |          |
      '——————————'
  `,
	},
	{
		Name:        "Minishell L3/42",
		Types:       []string{"School", "Favorite"},
		Description: "Recréer un shell Unix minimal en C pour comprendre les bases du fonctionnement d'un shell et de l'exécution de commandes.",
		LongDescription: `Le projet MiniShell est une implémentation simplifiée d'un shell Unix. L'objectif est de reproduire le fonctionnement d'un interpréteur de commandes, en gérant :

La lecture de l'entrée utilisateur.
L'analyse lexicale et syntaxique de la ligne de commande.
L'expansion des variables d'environnement.
L'exécution des commandes, incluant les commandes internes (builtins) et externes.
La gestion des redirections et des pipes.
La gestion des signaux.

Ce projet m'a permis de comprendre en profondeur le fonctionnement d'un shell, les interactions avec le système d'exploitation, et les défis liés à l'exécution de commandes. C'était une expérience très formatrice qui m'a donné une meilleure compréhension des systèmes Unix et de la programmation système en C.`,
		Tech: []string{"C", "Unix", "Makefile"},
		URL:  "https://github.com/Nacolis/42_L3_minishell",
	},
	{
		Name:            "FT_IRC 42",
		Types:           []string{"School"},
		Description:     "Recréer un serveur de chat IRC en C++ pour comprendre les protocoles de communication réseau et la gestion des connexions simultanées.",
		LongDescription: `Le projet FT_IRC consiste à implémenter un serveur de chat IRC (Internet Relay Chat) en C++. L'objectif est de comprendre les protocoles de communication réseau, la gestion des connexions simultanées, et les défis liés à la création d'un serveur de chat. Le projet implique la mise en place d'un serveur capable de gérer plusieurs clients, de créer des canaux de discussion, et de permettre aux utilisateurs de communiquer entre eux. C'était une expérience très enrichissante qui m'a permis d'approfondir mes connaissances en programmation réseau et en gestion de serveurs.`,
		Tech:            []string{"C++", "Unix", "Makefile"},
		URL:             "https://github.com/Nacolis/ft_irc",
	},

	{
		Name:            "🧑‍💻 Home Lab",
		Types:           []string{"Personal", "Favorite"},
		Description:     "Un home lab pour expérimenter avec différents systèmes d'exploitation, outils de virtualisation et technologies cloud, et auto-héberger certains services.",
		LongDescription: `J'ai mis en place un home lab pour expérimenter avec différents systèmes d'exploitation, outils de virtualisation et technologies cloud. Au départ un simple Raspberry Pi, le home lab comprend maintenant plusieurs serveurs physiques et virtuels, permettant de tester des configurations variées et d'apprendre à gérer des environnements complexes. J'utilise ce laboratoire pour explorer des sujets tels que la gestion de serveurs Linux, la virtualisation avec Proxmox, l'orchestration avec Kubernetes, et les services cloud comme AWS et GCP. C'est un espace d'apprentissage pratique qui me permet de renforcer mes compétences en administration système et en infrastructure, ainsi que d'auto-héberger certains services pour ma vie personnelle (TrueNAS, Immich, VPN, runner CI/CD...) et d'expérimenter avec les problématiques de sécurité que cela implique.`,
		Tech:            []string{"Linux", "Proxmox", "Kubernetes", "Docker", "SMB", "ZFS"},
		ASCII: `
		 HOME LAB
		[::::::::]
		[ o o  = ]
		[ o o  = ]
		[::::::::]
	`,
	},
	{
		Name:            "🧠 projet_gros_cerveau - ECN APP",
		Types:           []string{"Personal"},
		Description:     "Une application Flutter pour planifier ses révisions pour le concours de médecine.",
		LongDescription: `Une petite application développée en Flutter pour aider des étudiants en médecine à planifier leurs révisions pour le concours de l'ECN. L'application permet aux utilisateurs de créer des emplois du temps personnalisés, de suivre leur progression et d'accéder à des ressources d'étude.`,
		Tech:            []string{"Flutter", "Dart"},
		URL:             "https://github.com/Nacolis/projet_gros_cerveau",
	},
	{
		Name:            "Kaihoot - Can you guess the AI?",
		Types:           []string{"School"},
		Description:     "Un projet de groupe pour créer un jeu de quiz en ligne où les joueurs doivent deviner si les images sont générées par une IA ou par un humain.",
		LongDescription: `Projet pour le cours d'anglais : nous avons développé un jeu de quiz en ligne appelé "Kaihoot - Can you guess the AI?" où les joueurs sont présentés avec une série d'images et doivent deviner si elles ont été générées par une intelligence artificielle ou créées par un humain. Le projet impliquait la création d'une interface utilisateur attrayante, la génération d'images à l'aide de modèles d'IA, et la mise en place d'un système de score pour les joueurs. C'était un projet amusant qui m'a en plus permis d'explorer les WebSockets pour le temps réel, que je ne connaissais pas bien avant. Le projet a été bien accueilli par les étudiants et a suscité des discussions intéressantes sur l'intelligence artificielle générative (écologiquement, éthiquement, socialement, et le résultat en lui-même).`,
		Tech:            []string{"Flask", "WebSockets", "JavaScript", "HTML", "Tailwind", "Vite"},
		URL:             "https://github.com/Nacolis/L3_kaihoot_web",
	},

	{
		Name:            "🚀 Project auto deploy",
		Types:           []string{"Personal"},
		Description:     "Un projet pour automatiser le déploiement de mes projets personnels sur mon home lab à partir de mes dépôts GitHub/GitLab.",
		LongDescription: `J'ai développé un système d'automatisation du déploiement pour mes projets personnels, permettant de déployer facilement mes applications sur mon home lab ou sur des VPS à partir de mes dépôts GitHub/GitLab. Ce projet implique la création de pipelines CI/CD qui surveillent les changements dans mes dépôts et déclenchent automatiquement le processus de déploiement lorsque des mises à jour sont détectées. J'ai utilisé GitHub Actions ou GitLab CI pour orchestrer ces pipelines, et j'ai configuré des scripts de déploiement personnalisés pour gérer les différentes étapes du processus, y compris la construction, les tests et le déploiement sur mon infrastructure. Ce projet m'a permis de gagner du temps et d'assurer une mise à jour rapide et fiable de mes applications, et surtout d'apprendre à mettre en place des pipelines CI/CD efficaces pour mes projets personnels et professionnels.`,
		Tech:            []string{"GitHub Actions", "GitLab CI", "Docker", "Ansible", "VPS"},
		ASCII: `
	 {/}
      |
      v
   .------.
   |==== o|
   '------'
	`,
	},
	{
		Name:        "Projet tutoré Exploration du Langage et du Cerveau via l’Intelligence Artificielle",
		Types:       []string{"School"},
		Description: "Mon projet tutoré de L3 où j'ai exploré les liens entre le langage, le cerveau et l'intelligence artificielle.",
		LongDescription: `Pour mon projet tutoré de L3, j'ai choisi d'explorer les liens entre le langage, le cerveau et l'intelligence artificielle : un projet qui m'intéressait particulièrement, notamment pour son lien avec la médecine et la compréhension du fonctionnement du cerveau humain. J'ai mené une revue de littérature approfondie sur les modèles de langage et les neurosciences du langage. Nous avons ensuite développé une petite démonstration (avec Python, Transformers (GPT-2) et Ollama 3) pour illustrer nos hypothèses :
		1. Les modèles de langage, comme le cerveau, présentent une activité de ramping au cours de la lecture d’une phrase.
		2. La dimensionnalité intrinsèque des représentations augmentera plus fortement pour les phrases sémantiquement cohérentes que pour les phrases Jabberwocky, reflétant le coût computationnel de l’unification sémantique.
		3. Le profil de l’ID à travers les couches des Transformers montrera une expansion suivie d’une compression (profil Hunchback), mais cette dynamique sera perturbée par les stimuli Jabberwocky : le modèle échouant à converger vers une représentation stable faute de sens.`,
		Tech: []string{"Python", "Transformers", "Ollama", "Jupyter"},
		URL:  "https://github.com/Nacolis/L3_kaihoot_web",
	},

	{
		Name:            "ssh_portfolio",
		Types:           []string{"Personal"},
		Description:     "Mon portfolio interactif via SSH, construit avec Go et la bibliothèque Bubble Tea.",
		LongDescription: `Le projet sur lequel vous êtes actuellement, un portfolio accessible via SSH, que j'ai développé en utilisant le langage Go et la bibliothèque Bubble Tea. L'idée était de créer une expérience un peu originale pour présenter mon parcours et mes projets. Ce projet est inspiré par terminal.shop`,
		Tech:            []string{"Go", "Bubble Tea", "Lip Gloss", "Wish"},
		URL:             "github.com/nacolis/ssh_portfolio",
		ASCII: `
┌──────────────────┐
│ $ ssh portfolio  │
│  ┌──┐ ┌──┐ ┌──┐  │
│  │▓▓│ │░░│ │▒▒│  │
│  └──┘ └──┘ └──┘  │
│  > connected_    │
└──────────────────┘`,
	},
	{
		Name:            "Historique de position",
		Types:           []string{"Personal"},
		Description:     "Créer une carte de chaleur et une carte en 3D des déplacements à partir des données de position enregistrées par Google.",
		LongDescription: `Je voulais faire un projet de data visualisation, pour apprendre quelques bibliothèques comme NumPy, Pandas, Matplotlib, Folium, etc. J'ai donc décidé de traiter les données de position enregistrées via Google My Activity afin de créer une carte de chaleur des déplacements. C'était un projet qui m'a permis d'apprendre les bases du traitement de données et de la visualisation en Python.`,
		Tech:            []string{"Python", "Impression 3D", "NumPy", "Pandas", "Matplotlib", "Folium"},
	},
	{
		Name:            "Vélo connecté",
		Types:           []string{"School"},
		Description:     "Un vélo sur lequel j'ai ajouté un ESP32 CYD (écran), un GPS, un capteur à effet Hall pour la vitesse, et des LEDs.",
		LongDescription: `Je voulais essayer le réseau LoRa pour faire de l'IoT et utiliser des ESP32 CYD, donc j'ai monté ce projet. Ce n'était pas hyper compliqué, mais je ne connaissais pas le réseau LoRa avant, et c'était intéressant de voir comment faire communiquer des objets connectés sur de longues distances avec une faible consommation d'énergie.`,
		Tech:            []string{"Python", "Raspberry Pi", "Arduino", "MQTT", "Fusion 360", "Impression 3D"},
		URL:             "",
	},
	{
		Name:            "Bot_discord_42_gpt (Xavier-Niait)",
		Types:           []string{"Personal"},
		Description:     "Un bot Discord pour un serveur de 42 qui fait des commentaires selon le contexte de l'utilisateur (projet, niveau actuel, etc.).",
		LongDescription: `Un petit bot Discord que j'ai développé pour un serveur de 42 Paris, qui utilise GPT pour faire des commentaires personnalisés en fonction du contexte de l'utilisateur. L'idée était de créer une expérience amusante et interactive pour les étudiants, en leur permettant d'obtenir des réponses intelligentes et contextuelles sur le serveur Discord de 42. Le bot est capable de répondre à des questions sur les projets, le niveau actuel de l'utilisateur, et même de fournir des conseils ou des encouragements.`,
		Tech:            []string{"Python", "OpenAI API", "discord.py", "Serveur VPS", "Docker"},
		URL:             "",
	},
	{
		Name:            "Facial_rocket_launcher",
		Types:           []string{"Personal"},
		Description:     "Un lance-missiles sur 3 axes à visée automatique utilisant la reconnaissance faciale pour identifier les cibles.",
		LongDescription: `Ce projet avait pour but d'essayer des bibliothèques de reconnaissance faciale et d'apprendre à utiliser des moteurs et des Arduino. J'ai utilisé une caméra pour capturer des images en temps réel, puis j'ai implémenté un système de reconnaissance faciale pour identifier les cibles. Lorsqu'une cible est détectée, la tourelle sur 3 axes la suit ; une fois la cible verrouillée, le système déclenche un mécanisme qui allume les fusées vers la cible identifiée. Ce projet m'a permis de vraiment commencer à faire de l'électronique.`,
		Tech:            []string{"Python", "OpenCV", "Raspberry Pi", "Arduino", "Fusion 360", "Impression 3D"},
		URL:             "https://youtu.be/LhLGCdtldM8",
		ASCII: `
				>=>=>=> ---
				/
			 .---.    [+] 
			| (O) |  TARGET
			'-|-|-'  LOCKED
		   ___| |___
		  /_________\
		  `,
	},
	{
		Name:            "Dessin_gpt",
		Types:           []string{"Personal"},
		Description:     "Que se passe-t-il quand on donne un bras et un stylo à ChatGPT ?",
		LongDescription: `Ce projet, réalisé avec une amie artiste, était un projet pour les Beaux-Arts de Saint-Nazaire, où nous voulions montrer les limites de ChatGPT en lui donnant un bras et un stylo pour qu'il puisse dessiner. Notre but était de montrer que, bien que ChatGPT ait des connaissances du monde, il n'a pas de véritable compréhension de celui-ci et ne peut pas se représenter dans un monde physique. Nous avons donc connecté ChatGPT à une imprimante 3D modifiée (stylo à la place de la tête d'impression), qui permettait de bouger dans les 3D dimensions (la troisième ayant juste pour but de soulever le stylo). J'ai ensuite créé un algorithme permettant de simplifier des instructions, par exemple : cercle (coordonnées X, Y, rayon R), segment de (X1, Y1) à (X2, Y2), etc., pour que ChatGPT puisse ensuite générer un script de dessin. Nous avons ensuite demandé à ChatGPT de dessiner différentes choses, et le résultat était exactement ce qu'on attendait : une certaine cohérence dans les dessins, mais une incapacité totale à se représenter dans un espace physique, avec des dessins qui se chevauchent, des traits qui ne sont pas reliés, etc., et des choses impossibles physiquement. Par exemple, en lui demandant de dessiner une voiture en 2D, il y aura toujours 4 cercles pour les roues, ce qui est incohérent avec le fait qu'on fasse un dessin en 2D. C'était un projet amusant pour explorer les limites de ChatGPT et de la compréhension du monde physique par les modèles de langage.`,
		Tech:            []string{"Python", "OpenAI API", "Imprimante 3D modifiée", "G-code"},
		URL:             "",
	},
	{
		Name:            "STOP_PUB",
		Types:           []string{"Personal"},
		Description:     "Un système de reconnaissance de publicité pour la rejeter de la boîte aux lettres.",
		LongDescription: `Ce projet était une blague, mais quand même très intéressant : j'ai construit un système de reconnaissance de publicité pour la rejeter de ma boîte aux lettres. J'ai utilisé une caméra connectée à un Raspberry Pi pour capturer des images de ma boîte aux lettres, puis j'utilisais un modèle d'OCR pour détecter une publicité. Lorsqu'une publicité est détectée, le système déclenche un mécanisme pour la rejeter avant qu'elle n'entre dans la boîte. C'était un projet intéressant qui m'a permis de découvrir les possibilités de plus petits modèles pour de l'IoT.`,
		Tech:            []string{"Python", "Raspberry Pi", "Arduino", "Fusion 360", "Impression 3D"},
		URL:             "",
	},
	{
		Name:            "Home_Gpt",
		Types:           []string{"Personal"},
		Description:     "Une Google Home alimentée par Google Bard.",
		LongDescription: `Ce projet était une expérience pour créer une sorte de Google Home alimentée par Google Bard. L'idée était de voir comment on pouvait intégrer les capacités de Bard dans un assistant vocal personnalisé, et comment je pouvais le relier à d'autres systèmes domotiques (Home Assistant). J'ai utilisé l'API de Google pour connecter Bard à un microcontrôleur (Raspberry Pi) équipé d'un microphone et d'un haut-parleur. Le résultat était un assistant vocal capable de répondre à des questions, de fournir des informations et même de contrôler certains aspects de ma maison. C'était un projet amusant pour explorer les possibilités offertes par les modèles de langage dans le domaine de la domotique. Ce projet me fait beaucoup penser aux serveurs MCP que l'on voit aujourd'hui.`,
		Tech:            []string{"Python", "JavaScript", "Vertex AI", "Raspberry Pi"},
		URL:             "https://drive.google.com/drive/folders/13OkAaGMJEMoZZBJZA7ibO0-yQgCCkJZ1",
	},
	{
		Name:            "Insta_gpt3",
		Types:           []string{"Personal"},
		Description:     "Une démo de bot de chat Instagram alimenté par GPT-3",
		LongDescription: `Ce projet était une petite expérience pour créer un bot de chat Instagram alimenté par GPT-3. L'idée était de voir la réaction des gens face à un bot qui répond de manière intelligente et contextuelle sur Instagram. J'ai utilisé l'API d'OpenAI pour intégrer GPT-3, et le bot était capable de répondre à des messages directs avec des réponses générées de manière dynamique. C'était un projet amusant au tout début de l'arrivée des LLM, avant même ChatGPT.`,
		Tech:            []string{"Python", "OpenAI API", "Selenium"},
		URL:             "",
	},
}

// ─── Skills / Compétences ───────────────────────────────────────────────────

// ProjectCategories returns the ordered list of unique project types.
func ProjectCategories() []string {
	seen := map[string]bool{}
	var cats []string
	for _, p := range MyProjects {
		types := p.Types
		if len(types) == 0 {
			types = []string{"Other"}
		}
		for _, t := range types {
			if !seen[t] {
				seen[t] = true
				cats = append(cats, t)
			}
		}
	}
	return cats
}

// ProjectsByType returns projects filtered by type (a project appears in every matching category).
func ProjectsByType(typ string) []Project {
	var out []Project
	for _, p := range MyProjects {
		types := p.Types
		if len(types) == 0 {
			types = []string{"Other"}
		}
		for _, t := range types {
			if t == typ {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

type SkillCategory struct {
	Name   string
	Skills []string
}

var MySkills = []SkillCategory{
	{
		Name:   "Languages",
		Skills: []string{"Python", "Flutter", "Go", "C", "C++", "Dart", "JavaScript", "SQL", "OCaml", "Racket"},
	},
	{
		Name:   "Backend & Infra",
		Skills: []string{"Docker", "Kubernetes", "AWS", "GCP", "Ansible", "Linux", "Nginx", "Proxmox", "Windows Server"},
	},
	{
		Name:   "Databases",
		Skills: []string{"PostgreSQL", "Redis", "MongoDB", "SQLite"},
	},
	{
		Name:   "Tools & Practices",
		Skills: []string{"Git", "CI/CD (GitHub Actions et GitLab CI)", "Grafana", "Prometheus", "Figma", "Fusion 360"},
	},
}

// ─── Cursus / Formation ─────────────────────────────────────────────────────

type Formation struct {
	Period      string
	Title       string
	Institution string
	Description string
}

var MyFormations = []Formation{
	{
		Period:      "2023 — Actuellement",
		Title:       "Licence Informatique",
		Institution: "Université Paris 8 Vincennes-Saint-Denis",
		Description: "Licence d'informatique traitant l'informatique de manière très pratique, avec des projets concrets.",
	},
	{
		Period:      "2023 — Actuellement",
		Title:       "Expert en architecture informatique",
		Institution: "École 42 Paris",
		Description: "Formation d'informatique généraliste et pratique, avec une approche par projets et une forte culture de l'entraide et du travail en équipe.",
	},
	{
		Period:      "2022 — 2023",
		Title:       "L1 Mathématiques",
		Institution: "Université Paris Est Créteil (UPEC)",
		Description: "N'ayant pas obtenu de formation publique en informatique en première année, j'ai suivi une licence en mathématiques, avec des cours d'algèbre, d'analyse et de probabilités.",
	},

	{
		Period:      "2026",
		Title:       "Expert en architecture informatique",
		Institution: "(ISC)²",
		Description: "Certification professionnelle en sécurité de l'information, couvrant des domaines tels que la gestion des risques, la sécurité des réseaux, la cryptographie et la gouvernance de la sécurité.",
	},
	{
		Period:      "2025",
		Title:       "MOOC ANSSI",
		Institution: "ANSSI SecNumacadémie",
		Description: "Un MOOC de l'Agence nationale de la sécurité des systèmes d'information (ANSSI) qui couvre les fondamentaux de la sécurité informatique, les bonnes pratiques et les normes de sécurité pour les organisations.",
	},
}

// -- Work Experience /  ───────────────────────────────────────────────

type Experience struct {
	Period      string
	Title       string
	Company     string
	Description string
}

var MyExperiences = []Experience{
	{
		Period:      "2023 — Actuellement",
		Title:       "Freelance en charge de l'infrastructure informatique",
		Company:     "Agence Maël de Quelen",
		Description: `Je m'occupe de tout ce qui touche à l'informatique : serveurs Proxmox, DNS, NAS, VPN, LDAP, SIEM... ainsi que de la maintenance des ordinateurs. Ces expériences m'ont donné une vision très concrète du métier d'ingénieur systèmes et réseaux, et ont renforcé mon envie de me spécialiser dans la cybersécurité et, plus généralement, dans les réseaux.`,
	},
	{
		Period:      "2023",
		Title:       "Développement d'application mobile",
		Company:     "Taxi Karim",
		Description: `Création d'une application mobile pour une entreprise de taxi, permettant l'impression de tickets sur une imprimante thermique via Bluetooth.`,
	},
}
