pipeline {
    agent any

    stages {
        stage("Obtener codigo") {
            steps {
                echo "Codigo descargado desde GitHub"
            }
        }

        stage("Construir imagen Docker") {
            steps {
                sh 'docker build -t producto2-devops:${BUILD_NUMBER} .'
            }
        }

        stage("Cargar imagen en Minikube") {
            steps {
                sh 'sudo -u ubuntu /usr/local/bin/minikube image load producto2-devops:${BUILD_NUMBER}'
            }
        }

        stage("Despliegue") {
            steps {
                sh 'kubectl apply -f k8s/'
                sh 'kubectl set image deployment/producto2-devops producto2-devops=producto2-devops:${BUILD_NUMBER}'
            }
        }
    }
}