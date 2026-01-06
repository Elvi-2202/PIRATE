Ce projet est un générateur de posters Wanted inspirés de One Piece. Il permet de créer des fichiers PDF incluant le nom du pirate, sa prime et sa photo sur un fond personnalisé.

ETAPE 1 : LE PACKAGE PIRATE ET LA LOGIQUE METIER C'est la fondation du projet. Elle définit ce qu'est un pirate dans notre code. Une structure Pirate est créée avec trois propriétés : le nom, la prime et le chemin de l'image. Une interface nommée Saver est définie pour permettre d'enregistrer les données. La fonction New assure la validation des données : Le nom du pirate ne peut pas être vide. Le nom doit obligatoirement être écrit en majuscules. Si ce n'est pas le cas, le programme renvoie une erreur.

ETAPE 2 : STRUCTURE ET GENERATION PDF Cette partie concerne la création du package PDF. Le code gère le placement précis de l'image pour qu'elle remplisse le cadre blanc sans déformation. Le texte du nom est centré sous l'inscription Dead or Alive avec un décalage vertical pour plus de clarté. La police a été configurée pour éviter les erreurs d'affichage et les caractères spéciaux invisibles.

ETAPE 3 : PARSING CSV Cette étape permet de traiter plusieurs pirates en une seule fois. Le programme lit un fichier nommé exemple.csv. Chaque ligne du fichier respecte ce format : Nom;Prime;Image. Le séparateur utilisé est le point virgule.

ETAPE 4 : MODE CLI Cette étape permet d'utiliser le programme de manière manuelle. L'utilisateur passe des arguments directement dans le terminal pour générer un seul poster sans passer par un fichier CSV.

DOCKERISATION Le projet est configuré pour fonctionner dans un conteneur. Le Dockerfile compile le code en un binaire statique nommé pirate app. Cela garantit que le programme fonctionne sur n'importe quel ordinateur de la même façon.

UTILISATION DEPUIS LE TERMINAL

Pour le mode manuel : go run main.go cli name "LUFFY" prime "3,000,000,000" img "luffy.jpg"

Pour le mode automatique : go run main.go file path "exemple.csv"

UTILISATION AVEC DOCKER

Construction de l'image : docker build t pirate gen .

Lancement du mode manuel : docker run rm v ${PWD}:/app pirate gen cli name "LUFFY" prime "3,000,000,000" img "luffy.jpg"

Lancement du mode CSV : docker run rm v ${PWD}:/app pirate gen file path "exemple.csv"

RECAPITULATIF DES DOSSIERS: pirate : Contient la logique de validation et la structure de base. 
pdf : Gère la création visuelle du document. 
csvparser : Gère la lecture des fichiers de données. 
main.go : Coordonne les actions selon les choix de l'utilisateur. 
Dockerfile : Permet de créer l'image Docker du projet.