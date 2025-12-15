import { Injectable } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Observable } from 'rxjs';
import { AuthService } from './auth.service';

export interface Post {
  id?: number;
  author: string;
  content: string;
}

@Injectable({
  providedIn: 'root'
})
export class PostService {

  private apiUrl = 'http://localhost:8080/posts'; // backend Go

  constructor(private http: HttpClient, private auth: AuthService) {}

  // Récupérer tous les posts (optionnellement filtrés par amis du user)
  getPosts(userId?: number): Observable<Post[]> {
    const url = userId ? `${this.apiUrl}?userId=${userId}` : this.apiUrl;
    return this.http.get<Post[]>(url);
  }

  // Ajouter un post
  addPost(post: Post): Observable<Post> {
    return this.http.post<Post>(this.apiUrl, post);
  }

  // Supprimer un post
  deletePost(id: number): Observable<any> {
    const current = this.auth.getCurrentUser();
    let headers = new HttpHeaders();
    if (current && (current as any).username) {
      headers = headers.set('X-Username', (current as any).username);
    }
    return this.http.delete(`${this.apiUrl}/${id}`, { headers });
  }

  // Mettre à jour un post
  updatePost(post: Post): Observable<Post> {
    if (!post.id) throw new Error('Post id required for update');
    const current = this.auth.getCurrentUser();
    let headers = new HttpHeaders();
    if (current && (current as any).username) {
      headers = headers.set('X-Username', (current as any).username);
    }
    return this.http.put<Post>(`${this.apiUrl}/${post.id}`, post, { headers });
  }
}
