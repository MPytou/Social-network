import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Router } from '@angular/router';
import { Observable, of } from 'rxjs';
import { map, catchError } from 'rxjs/operators';

export type User = {
  id: number;
  username: string;
  email: string;
  role: 'user' | 'admin';
};

export type AuthResponse = {
  user: User;
  token: string;
};

@Injectable({ providedIn: 'root' })
export class AuthService {
  private storageKey = 'projetasa_currentUser';
  private apiUrl = 'http://localhost:8080/auth';

  constructor(private http: HttpClient, private router: Router) {
    this.loadUserFromStorage();
  }

  register(username: string, password: string, email?: string): Observable<AuthResponse | null> {
    return this.http.post<AuthResponse>(`${this.apiUrl}/register`, {
      username,
      password,
      email: email || ''
    }).pipe(
      map(response => {
        this.setCurrentUser(response.user);
        return response;
      }),
      catchError(() => {
        return of(null);
      })
    );
  }

  login(username: string, password: string): Observable<AuthResponse | null> {
    return this.http.post<AuthResponse>(`${this.apiUrl}/login`, {
      username,
      password
    }).pipe(
      map(response => {
        this.setCurrentUser(response.user);
        return response;
      }),
      catchError(() => {
        return of(null);
      })
    );
  }

  logout() {
    localStorage.removeItem(this.storageKey);
    this.router.navigate(['/login']);
  }

  deleteAccount(userId: number): Observable<any> {
    return this.http.delete(`http://localhost:8080/users/${userId}`).pipe(
      map(response => {
        // Supprimer l'utilisateur du localStorage et rediriger vers login
        localStorage.removeItem(this.storageKey);
        this.router.navigate(['/login']);
        return response;
      }),
      catchError(error => {
        console.error('Erreur suppression compte:', error);
        return of(null);
      })
    );
  }

  getCurrentUser(): User | null {
    const s = localStorage.getItem(this.storageKey);
    if (!s) return null;
    try {
      return JSON.parse(s) as User;
    } catch {
      return null;
    }
  }

  private setCurrentUser(user: User) {
    localStorage.setItem(this.storageKey, JSON.stringify(user));
  }

  private loadUserFromStorage() {
    // Charger l'utilisateur depuis localStorage au démarrage
    const s = localStorage.getItem(this.storageKey);
    if (s) {
      try {
        JSON.parse(s);
      } catch {
        localStorage.removeItem(this.storageKey);
      }
    }
  }
}
