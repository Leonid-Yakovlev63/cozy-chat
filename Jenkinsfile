@Library('jenkins-shared-lib') _

pipeline {
    agent any

    parameters {
        string(name: 'GIT_USERNAME', defaultValue: 'Leonid-Yakovlev63', description: 'GitHub username')
        string(name: 'GIT_REPOSITORY', defaultValue: 'cozy-chat', description: 'Имя репозитория на GitHub')
        string(name: 'GIT_BRANCH', defaultValue: 'feature/kubernetes', description: 'Git Branch')
        booleanParam(name: 'SAVE_IMAGE_LOCALLY', defaultValue: true, description: 'Сохранить Docker-образ в артефактах Jenkins?')
    }

    environment {
        DOCKER_IMAGE = "${params.GIT_REPOSITORY}:${env.BUILD_NUMBER}"
    }

    stages {
        stage('Checkout') {
            steps {
                checkout([
                    $class: 'GitSCM',
                    branches: [[name: "*/${params.GIT_BRANCH}"]],
                    doGenerateSubmoduleConfigurations: false,
                    extensions: [],
                    submoduleCfg: [],
                    userRemoteConfigs: [[
                        url: "https://github.com/${params.GIT_USERNAME}/${params.GIT_REPOSITORY}.git"
                    ]]
                ])
            }
        }
        stage('Парсинг конфига') {
            steps {
                script {
                    def config = readYaml file: '.build/ci.yaml'

					// Golang
                    def goVersion = config?.tools?.golang?.version

                    if (!goVersion) {
                        error 'В .build/ci.yaml не задано tools.golang.version'
                    }

                    env.GO_VERSION = goVersion.toString()
                }
            }
        }
        stage('Сборка приложения') {
            steps {
                script {
                    withGolang(env.GO_VERSION) {
                        sh 'go mod vendor'
                        sh 'go test -v ./...'
                        sh 'CGO_ENABLED=0 go build -mod=vendor -o chat ./cmd/app'
                    }
                }
            }
        }
        stage('Сборка образа') {
            steps {
                sh 'docker build -t "$DOCKER_IMAGE" .'
            }
        }
        stage('Сохранение образа локально') {
            when {
                expression { params.SAVE_IMAGE_LOCALLY }
            }
            steps {
                sh 'docker image save --output docker-image.tar "$DOCKER_IMAGE"'
                archiveArtifacts artifacts: 'docker-image.tar'
            }
        }
    }
    post {
        cleanup {
            cleanWs()
        }
    }
}
