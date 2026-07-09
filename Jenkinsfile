pipeline {
    agent { label 'win11-local-agent'}


    environment {
        GO111MODULE = 'on'
        APP_NAME    = 'my-go-app'
    }

    stages {
        stage('Checkout') {
            steps {
                git branch: 'main', url: 'https://github.com/kartikeyakrishna/go.git'
            }
        }

        stage('Dependencies') {
            steps {
                bat 'go mod tidy'
            }
        }

        stage('Lint') {
            steps {
                bat 'go vet ./...'
            }
        }

        stage('Test') {
            steps {
                bat 'go test -v ./...'
            }
        }

        stage('Build') {
            steps {
                bat "go build -o ${APP_NAME}.exe ."
            }
        }

        stage('Archive') {
            steps {
                archiveArtifacts artifacts: "${APP_NAME}.exe", fingerprint: true
            }
        }
    }

    post {
        success {
            echo "Pipeline succeeded for ${APP_NAME}"
        }
        failure {
            echo "Pipeline failed for ${APP_NAME}"
        }
        always {
            cleanWs()
        }
    }
}
