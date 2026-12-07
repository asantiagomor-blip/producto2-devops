pipeline {
    agent any

    stages {
        stage("Obtener código") {
            steps {
                echo "Código obtenido desdde GitHub"
            }
        }

        stage("Construir imagen Docker") {
            steps {
                sh "docker build -t producto2-devops:1.0 ."
            }
        }

        stage("Despliegue") {
            steps {
                sh "kubectl apply -f k8s/"
            }
        }
    }
}