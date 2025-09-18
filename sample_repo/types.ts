/**
 * Sample TypeScript file for testing Function Extractor
 * Demonstrates various TypeScript constructs including interfaces, types, classes, and imports.
 */

import { Component } from 'react';
import type { Props } from './types';

// Interface definition
interface User {
    id: number;
    name: string;
    email: string;
    isActive: boolean;
}

// Type alias
type UserRole = 'admin' | 'user' | 'guest';

// Generic interface
interface Repository<T> {
    findById(id: number): T | null;
    save(entity: T): T;
    delete(id: number): boolean;
}

// Class implementing interface
class UserRepository implements Repository<User> {
    private users: User[] = [];
    
    findById(id: number): User | null {
        return this.users.find(user => user.id === id) || null;
    }
    
    save(user: User): User {
        const existingIndex = this.users.findIndex(u => u.id === user.id);
        if (existingIndex >= 0) {
            this.users[existingIndex] = user;
        } else {
            this.users.push(user);
        }
        return user;
    }
    
    delete(id: number): boolean {
        const index = this.users.findIndex(user => user.id === id);
        if (index >= 0) {
            this.users.splice(index, 1);
            return true;
        }
        return false;
    }
    
    getAllUsers(): User[] {
        return [...this.users];
    }
}

// React component class
class UserComponent extends Component<UserProps> {
    private userRepository: UserRepository;
    
    constructor(props: UserProps) {
        super(props);
        this.userRepository = new UserRepository();
    }
    
    render(): JSX.Element {
        const { user } = this.props;
        return (
            <div className="user-component">
                <h2>{user.name}</h2>
                <p>Email: {user.email}</p>
                <p>Role: {user.role}</p>
            </div>
        );
    }
    
    private handleUserUpdate = (updatedUser: User): void => {
        this.userRepository.save(updatedUser);
        this.forceUpdate();
    };
}

// Enum
enum Status {
    PENDING = 'pending',
    APPROVED = 'approved',
    REJECTED = 'rejected'
}

// Generic function
function processItems<T>(items: T[], processor: (item: T) => T): T[] {
    return items.map(processor);
}

// Async function with proper typing
async function fetchUser(id: number): Promise<User | null> {
    try {
        const response = await fetch(`/api/users/${id}`);
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        const user: User = await response.json();
        return user;
    } catch (error) {
        console.error('Error fetching user:', error);
        return null;
    }
}

// Function with overloads
function formatValue(value: string): string;
function formatValue(value: number): string;
function formatValue(value: boolean): string;
function formatValue(value: string | number | boolean): string {
    if (typeof value === 'string') {
        return value.toUpperCase();
    } else if (typeof value === 'number') {
        return value.toFixed(2);
    } else {
        return value ? 'YES' : 'NO';
    }
}

// Export statements
export { User, UserRole, UserRepository, UserComponent };
export type { Repository };
export default UserComponent;
