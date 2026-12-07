package com.kaja.pos.network

import io.ktor.client.*
import io.ktor.client.call.*
import io.ktor.client.content.*
import io.ktor.client.engine.*
import io.ktor.client.plugins.*
import io.ktor.client.plugins.content.negotiation.*
import io.ktor.client.plugins.logging.*
import io.ktor.client.request.*
import io.ktor.client.statement.*
import io.ktor.serialization.kotlinx.json.*
import kotlinx.coroutines.*
import kotlinx.serialization.*
import com.kaja.pos.models.*

class KtorClient(private val baseUrl: String, private val coroutineScope: CoroutineScope = CoroutineScope(Dispatchers.Default)) {

    private val client = HttpClient(CIO) {
        install(Logging) {
            level = LogLevel.INFO
            logger = Logger.DEFAULT
        }
        install(ContentNegotiation) {
            json(Json {
                prettyPrint = true
                ignoreUnknownKeys = true
            })
        }
        defaultRequest {
            url(baseUrl)
            contentType(ContentType.Application.Json)
            header("Accept", "application/json")
            header("User-Agent", "Kaja-POS-KMP/1.0")
        }
    }

    suspend fun <T : Any> get(path: String, headers: Map<String, String> = emptyMap()): T {
        return coroutineScope.coroutineContext {
            client.get(path) {
                headers.entries.forEach { (key, value) -> header(key, value) }
            }.body()
        }
    }

    suspend fun <T : Any, R : Any> post(path: String, body: T, headers: Map<String, String> = emptyMap()): R {
        return coroutineScope.coroutineContext {
            client.post(path) {
                headers.entries.forEach { (key, value) -> header(key, value) }
                setBody(body)
            }.body()
        }
    }

    suspend fun <T : Any> put(path: String, body: T, headers: Map<String, String> = emptyMap()): T {
        return coroutineScope.coroutineContext {
            client.put(path) {
                headers.entries.forEach { (key, value) -> header(key, value) }
                setBody(body)
            }.body()
        }
    }

    suspend fun delete(path: String, headers: Map<String, String> = emptyMap()): HttpResponse {
        return coroutineScope.coroutineContext {
            client.delete(path) {
                headers.entries.forEach { (key, value) -> header(key, value) }
            }
        }
    }

    suspend fun close() {
        client.close()
    }
}

// Factory para crear instancias del cliente
fun createApiClient(baseUrl: String, coroutineScope: CoroutineScope = CoroutineScope(Dispatchers.Default)): KtorClient {
    return KtorClient(baseUrl, coroutineScope)
}